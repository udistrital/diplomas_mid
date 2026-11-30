package controllers

import (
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
		{body: `{"token":"invalid-token"}`, status: 403},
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
