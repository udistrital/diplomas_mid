package controllers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/udistrital/diplomas_mid/services"
)

type DiplomaVerificacionController struct{ APIController }

// Archivo recupera un único original autorizado por token QR validado en Firma.
func (c *DiplomaVerificacionController) Archivo() {
	c.Ctx.Output.Header("Cache-Control", "no-store")
	c.Ctx.Request.Body = http.MaxBytesReader(c.Ctx.ResponseWriter, c.Ctx.Request.Body, 32768)
	payload, err := decodeBody[struct {
		IDVerificacion string `json:"id_verificacion"`
	}](&c.Controller)
	if err != nil {
		c.writeError(http.StatusBadRequest, services.ErrInvalidInput)
		return
	}
	ctx, cancel := context.WithTimeout(c.Ctx.Request.Context(), 35*time.Second)
	defer cancel()
	binary, err := services.RecuperarDiplomaVerificacion(ctx, payload.IDVerificacion)
	if err != nil {
		status := mapServiceError(err)
		if errors.Is(err, services.ErrDiplomaQRNotAuthorized) {
			status = http.StatusForbidden
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		if errors.Is(err, services.ErrDiplomaOriginalNotFound) {
			status = http.StatusNotFound
		}
		c.writeError(status, err)
		return
	}
	c.Ctx.Output.Header("Content-Type", "application/pdf")
	c.Ctx.Output.Header("Content-Disposition", `inline; filename="diploma.pdf"`)
	c.Ctx.Output.Header("X-Content-Type-Options", "nosniff")
	c.Ctx.Output.SetStatus(http.StatusOK)
	_ = c.Ctx.Output.Body(binary)
}
