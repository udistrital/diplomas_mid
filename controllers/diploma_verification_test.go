package controllers

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
)

func TestArchivoVerificacionRechazaAntesDeS3(t *testing.T) {
	calls := 0
	firma := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/api/v1/qr/resolve" || r.Method != "POST" {
			t.Errorf("destino inesperado: %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"Status":"403","Error":"Firma inactiva"}`))
	}))
	defer firma.Close()
	t.Setenv("FIRMA_ELECTRONICA_MID_URL", firma.URL+"/api")
	app := beego.NewHttpSever()
	app.Router("/v1/diplomas/verificacion/archivo", &DiplomaVerificacionController{}, "post:Archivo")
	for _, tc := range []struct {
		body   string
		status int
	}{
		{body: `{`, status: 400},
		{body: `{}`, status: 400},
		{body: `{"token":"legacy-field"}`, status: 400},
		{body: `{"id_verificacion":"invalid-token"}`, status: 403},
	} {
		res := httptest.NewRecorder()
		app.Handlers.ServeHTTP(res, httptest.NewRequest("POST", "/v1/diplomas/verificacion/archivo", strings.NewReader(tc.body)))
		if res.Code != tc.status {
			t.Fatalf("HTTP=%d esperado=%d: %s", res.Code, tc.status, res.Body.String())
		}
		if res.Header().Get("Cache-Control") != "no-store" {
			t.Error("respuesta cacheable")
		}
	}
	if calls != 1 {
		t.Fatalf("consultas Firma=%d", calls)
	}
}

func TestArchivoVerificacionNoConsultaCRUD(t *testing.T) {
	const identifier = "00000000-0000-0000-0000-000000000001"
	original := []byte("%PDF-test")
	hash := fmt.Sprintf("%x", sha256.Sum256(original))
	crudCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/qr/resolve":
			fmt.Fprintf(w, `{"Status":"200","res":{"repositorio_documental":"diplomas","firma_id":%q,"uuid_documento":%q,"documento_id":"7","hash_sha256":%q}}`, identifier, identifier, hash)
		case "/test-bucket":
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprintf(w, `<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><IsTruncated>false</IsTruncated><Contents><Key>diplomas/%s/original.pdf</Key></Contents></ListBucketResult>`, identifier)
		case "/test-bucket/diplomas/" + identifier + "/original.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Write(original)
		case "/v1/documento_digital/7", "/v1/diploma_digital/":
			crudCalls++
			t.Error("verificación no debe consultar CRUD")
			w.WriteHeader(401)
		default:
			t.Errorf("destino inesperado %s", r.URL)
			w.WriteHeader(501)
		}
	}))
	defer upstream.Close()
	for key, value := range map[string]string{"FirmaElectronicaMidURL": upstream.URL + "/api", "DiplomasCrudURL": upstream.URL, "AWSEndpointURL": upstream.URL, "AWSRegion": "us-east-1", "AWSAccessKeyID": "test", "AWSSecretAccessKey": "test", "DiplomasS3Bucket": "test-bucket"} {
		old, _ := beego.AppConfig.String(key)
		beego.AppConfig.Set(key, value)
		t.Cleanup(func() { beego.AppConfig.Set(key, old) })
	}
	app := beego.NewHttpSever()
	app.Router("/v1/diplomas/verificacion/archivo", &DiplomaVerificacionController{}, "post:Archivo")
	req := httptest.NewRequest("POST", "/v1/diplomas/verificacion/archivo", strings.NewReader(`{"id_verificacion":"signed-token"}`))

	req.Header.Set("Accept", "application/json")
	res := httptest.NewRecorder()
	app.Handlers.ServeHTTP(res, req)
	if res.Code != 200 || crudCalls != 0 {
		t.Fatalf("HTTP=%d consultasCRUD=%d: %s", res.Code, crudCalls, res.Body.String())
	}
	if res.Body.String() != string(original) {
		t.Fatal("no devolvió PDF original")
	}
}
