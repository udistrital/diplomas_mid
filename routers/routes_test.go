package routers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
	_ "github.com/udistrital/diplomas_mid/routers"
)

func TestActionRoutesKeepIdentifierLast(t *testing.T) {
	for _, tc := range []struct{ method, path string }{
		{"GET", "/v1/documento_digital/diploma/preview/invalid"},
		{"POST", "/v1/documento_digital/diploma/preview/invalid"},
		{"POST", "/v1/documento_digital/firmar/invalid"},
		{"DELETE", "/v1/documento_digital/firma/invalid"},
		{"GET", "/v1/ceremonias/programas/estudiantes/invalid"},
		{"GET", "/v1/ceremonias/firmas/invalid"},
		{"POST", "/v1/ceremonias/firmas/invalid"},
		{"GET", "/v1/ceremonias/firmas-decano/invalid"},
		{"POST", "/v1/ceremonias/firmas-decano/invalid"},
		{"GET", "/v1/ceremonias/firmas-secretaria-general/invalid"},
		{"POST", "/v1/ceremonias/firmas-secretaria-general/invalid"},
		{"GET", "/v1/ceremonias/firmas-rector/invalid"},
		{"POST", "/v1/ceremonias/firmas-rector/invalid"},
		{"POST", "/v1/ceremonias/asignar/invalid"},
		{"DELETE", "/v1/ceremonias/programa/invalid"},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			result := httptest.NewRecorder()
			beego.BeeApp.Handlers.ServeHTTP(result, httptest.NewRequest(tc.method, tc.path, nil))
			if result.Code != http.StatusBadRequest {
				t.Fatalf("ruta no alcanzó validación: HTTP %d %s", result.Code, result.Body.String())
			}
		})
	}
}
