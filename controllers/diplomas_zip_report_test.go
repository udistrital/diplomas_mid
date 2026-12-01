package controllers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
)

func TestDescargarSoloReporteRespondeXLSXSinDescargarPDF(t *testing.T) {
	const identifier = "00000000-0000-0000-0000-000000000001"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/ceremonia_facultad_programa/":
			fmt.Fprint(w, `[{"id":11,"facultad_id":14,"activo":true,"ceremonia_grado":{"id":3,"periodo_id":77,"activo":true,"fecha_ceremonia":"2026-11-25","lugar":"Auditorio"}}]`)
		case "/v1/ceremonia_estudiante/":
			fmt.Fprintf(w, `[{"id":1,"activo":true,"documento_digital":{"id":7,"uuid_documento":%q,"codigo_estudiante":123}}]`, identifier)
		case "/v1/diploma_digital/":
			fmt.Fprint(w, `[{"id":70,"nombre_estudiante":"Estudiante","titulo_otorgado":"Ingeniería"}]`)
		case "/v1/dependencia/14":
			fmt.Fprint(w, `{"Id":14,"Nombre":"Facultad de Ingeniería"}`)
		case "/api/v2/firma_electronica/reporte":
			fmt.Fprintf(w, `{"firmas":[{"firma_id":"signature","documento_id":7,"uuid_documento":%q,"repositorio_documental":"diplomas","activo":true,"qr_url_segura":"https://verify.test/?id_verificacion=example"}]}`, identifier)
		case "/test-bucket":
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprintf(w, `<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><IsTruncated>false</IsTruncated><Contents><Key>diplomas/%s/original.pdf</Key></Contents></ListBucketResult>`, identifier)
		default:
			t.Errorf("consulta no esperada (no debe descargar PDF): %s", r.URL)
			w.WriteHeader(501)
		}
	}))
	defer upstream.Close()
	for key, value := range map[string]string{"DiplomasCrudURL": upstream.URL, "FirmaElectronicaMidURL": upstream.URL + "/api", "OikosAPIURL": upstream.URL, "AWSEndpointURL": upstream.URL, "AWSRegion": "us-east-1", "AWSAccessKeyID": "test", "AWSSecretAccessKey": "test", "DiplomasS3Bucket": "test-bucket"} {
		old, _ := beego.AppConfig.String(key)
		beego.AppConfig.Set(key, value)
		t.Cleanup(func() { beego.AppConfig.Set(key, old) })
	}
	app := beego.NewHttpSever()
	app.Router("/v1/diplomas/registro-control/archivo", &DiplomasZIPController{}, "get:Descargar")
	req := httptest.NewRequest("GET", "/v1/diplomas/registro-control/archivo?periodo_id=77&facultad_id=14&ceremonia_id=3&solo_reporte=true", nil)
	req.Header.Set("Authorization", "Bearer test-report")
	result := httptest.NewRecorder()
	app.Handlers.ServeHTTP(result, req)
	if result.Code != 200 {
		t.Fatalf("HTTP=%d: %s", result.Code, result.Body.String())
	}
	if result.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("tipo incorrecto %s", result.Header().Get("Content-Type"))
	}
	if result.Header().Get("Content-Disposition") != `attachment; filename="reportes_diplomas.xlsx"` {
		t.Fatal("nombre de reporte incorrecto")
	}
	workbook, err := zip.NewReader(bytes.NewReader(result.Body.Bytes()), int64(result.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, file := range workbook.File {
		if file.Name == "xl/worksheets/sheet1.xml" {
			found = true
		}
	}
	if !found {
		t.Fatal("respuesta no es un XLSX")
	}
}

func TestSoloReporteRechazaBooleanoInvalido(t *testing.T) {
	app := beego.NewHttpSever()
	app.Router("/v1/diplomas/registro-control/archivo", &DiplomasZIPController{}, "get:Descargar")
	req := httptest.NewRequest(http.MethodGet, "/v1/diplomas/registro-control/archivo?solo_reporte=invalido", nil)
	req.Header.Set("Authorization", "Bearer test-report")
	result := httptest.NewRecorder()
	app.Handlers.ServeHTTP(result, req)
	if result.Code != 400 {
		t.Fatalf("HTTP=%d", result.Code)
	}
}
