package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecuperarDiplomaVerificacion(t *testing.T) {
	const uuid = "00000000-0000-0000-0000-000000000001"
	original := []byte("%PDF-1.7\noriginal firmado\n%%EOF")
	hash := sha256.Sum256(original)
	for _, tc := range []struct {
		name                string
		authStatus          int
		repo, identifier    string
		files               int
		truncated, tampered bool
		wantError           bool
	}{
		{name: "original", authStatus: 200, repo: "diplomas", identifier: uuid, files: 1},
		{name: "token invalido", authStatus: 400, wantError: true},
		{name: "firma inactiva", authStatus: 403, wantError: true},
		{name: "firma no disponible", authStatus: 503, wantError: true},
		{name: "otro repositorio", authStatus: 200, repo: "nuxeo", identifier: uuid, wantError: true},
		{name: "uuid malicioso", authStatus: 200, repo: "diplomas", identifier: "../otro", wantError: true},
		{name: "ausente", authStatus: 200, repo: "diplomas", identifier: uuid, wantError: true},
		{name: "ambiguo", authStatus: 200, repo: "diplomas", identifier: uuid, files: 2, wantError: true},
		{name: "listado incompleto", authStatus: 200, repo: "diplomas", identifier: uuid, files: 1, truncated: true, wantError: true},
		{name: "alterado", authStatus: 200, repo: "diplomas", identifier: uuid, files: 1, tampered: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s3Calls := 0
			documentUUID := uuid
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/qr/resolve":
					if r.Method != "POST" || r.URL.RawQuery != "" {
						t.Errorf("contrato inválido: %s %s", r.Method, r.URL)
					}
					var payload map[string]string
					if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload["token"] != "signed-token" {
						t.Error("token no recibido")
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.authStatus)
					fmt.Fprintf(w, `{"Status":"200","res":{"repositorio_documental":%q,"uuid_documento":%q,"firma_id":%q,"documento_id":"7","hash_sha256":%q}}`, tc.repo, tc.identifier, tc.identifier, hex.EncodeToString(hash[:]))
				case "/v1/documento_digital/7":
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"id":7,"activo":true,"uuid_documento":%q,"nombre_estudiante":"Nombre documento","titulo_otorgado":"Título documento"}`, documentUUID)
				case "/v1/diploma_digital/":
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `[{"id":70,"nombre_estudiante":"Estudiante diploma","titulo_otorgado":"Ingeniería"}]`)
				case "/test-bucket":
					s3Calls++
					if r.URL.Query().Get("prefix") != "diplomas/"+uuid+"/" {
						t.Error("consulta fuera del prefijo autorizado")
					}
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprintf(w, `<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><IsTruncated>%t</IsTruncated>`, tc.truncated)
					for i := 0; i < tc.files; i++ {
						fmt.Fprintf(w, `<Contents><Key>diplomas/%s/%d.pdf</Key></Contents>`, uuid, i)
					}
					fmt.Fprint(w, `</ListBucketResult>`)
				case "/test-bucket/diplomas/" + uuid + "/0.pdf":
					s3Calls++
					w.Header().Set("Content-Type", "application/pdf")
					if tc.tampered {
						w.Write([]byte("%PDF-alterado"))
					} else {
						w.Write(original)
					}
				default:
					t.Errorf("endpoint inesperado: %s", r.URL)
					w.WriteHeader(501)
				}
			}))
			defer server.Close()
			for key, value := range map[string]string{"DiplomasCrudURL": server.URL, "FirmaElectronicaMidURL": server.URL + "/api", "AWSEndpointURL": server.URL, "AWSRegion": "us-east-1", "AWSAccessKeyID": "test", "AWSSecretAccessKey": "test", "DiplomasS3Bucket": "test-bucket"} {
				configReporteTest(t, key, value)
			}
			got, err := RecuperarDiplomaVerificacion(context.Background(), "signed-token")
			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v", err)
			}
			if !tc.wantError && string(got) != string(original) {
				t.Fatal("PDF original alterado")
			}
			if tc.name == "original" {
				var datos DiplomaVerificacionDatos
				_, err := RecuperarDiplomaVerificacion(context.Background(), "signed-token", &datos)
				if err != nil || datos.NombreEstudiante != "Estudiante diploma" || datos.TituloOtorgado != "Ingeniería" {
					t.Fatalf("metadatos incorrectos: %+v %v", datos, err)
				}
				documentUUID = "otro-uuid"
				if _, err := RecuperarDiplomaVerificacion(context.Background(), "signed-token", &datos); err != ErrDiplomaQRNotAuthorized {
					t.Fatalf("permitió metadatos ajenos: %v", err)
				}

			}
			if tc.authStatus != 200 || tc.repo != "diplomas" || tc.identifier != uuid {
				if s3Calls != 0 {
					t.Fatal("acceso S3 sin autorización")
				}
			}
		})
	}
}

func TestRecuperarDiplomaVerificacionSinToken(t *testing.T) {
	if _, err := RecuperarDiplomaVerificacion(context.Background(), ""); err != ErrInvalidInput {
		t.Fatalf("error=%v", err)
	}
}
