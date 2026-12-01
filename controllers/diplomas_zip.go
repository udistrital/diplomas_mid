package controllers

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/udistrital/diplomas_mid/services"
)

type DiplomasZIPController struct {
	APIController
	Service services.DiplomasZIPService
}

func (c *DiplomasZIPController) Opciones() {
	token := c.Ctx.Request.Header.Get("Authorization")
	if !strings.HasPrefix(token, "Bearer ") {
		c.writeError(http.StatusUnauthorized, services.ErrNoActiveRole)
		return
	}
	periodoID := int64(0)
	if raw := c.GetString("periodo_id"); raw != "" {
		var err error
		periodoID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || periodoID <= 0 {
			c.writeError(http.StatusBadRequest, services.ErrInvalidInput)
			return
		}
	}
	ctx := context.WithValue(c.Ctx.Request.Context(), "Authorization", token)
	result, err := c.Service.Catalogo(ctx, periodoID)
	if err != nil {
		c.writeError(mapServiceError(err), err)
		return
	}
	c.writeJSON(http.StatusOK, result)
}

func (c *DiplomasZIPController) Descargar() {
	token := c.Ctx.Request.Header.Get("Authorization")
	if !strings.HasPrefix(token, "Bearer ") {
		c.writeError(http.StatusUnauthorized, services.ErrNoActiveRole)
		return
	}
	ceremoniaID, _ := strconv.ParseInt(c.GetString("ceremonia_id"), 10, 64)
	facultadID, _ := strconv.ParseInt(c.GetString("facultad_id"), 10, 64)
	incluirReporte := false
	if raw := c.GetString("incluir_reporte"); raw != "" {
		var err error
		incluirReporte, err = strconv.ParseBool(raw)
		if err != nil {
			c.writeError(http.StatusBadRequest, services.ErrInvalidInput)
			return
		}
	}
	soloReporte := false
	if raw := c.GetString("solo_reporte"); raw != "" {
		var err error
		soloReporte, err = strconv.ParseBool(raw)
		if err != nil {
			c.writeError(http.StatusBadRequest, services.ErrInvalidInput)
			return
		}
	}
	periodoID := int64(0)
	if raw := c.GetString("periodo_id"); raw != "" {
		var err error
		periodoID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || periodoID <= 0 {
			c.writeError(http.StatusBadRequest, services.ErrInvalidInput)
			return
		}
	}
	ctx := context.WithValue(c.Ctx.Request.Context(), "Authorization", token)
	content, err := c.Service.Generar(ctx, services.DiplomasZIPInput{PeriodoID: periodoID, CeremoniaID: ceremoniaID, FacultadID: facultadID, IncluirReporte: incluirReporte, SoloReporte: soloReporte})
	if err != nil {
		c.writeError(mapServiceError(err), err)
		return
	}
	c.Ctx.Output.Header("Content-Type", "application/zip")
	c.Ctx.Output.Header("Content-Disposition", "attachment; filename=\"diplomas.zip\"")
	if soloReporte {
		c.Ctx.Output.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		c.Ctx.Output.Header("Content-Disposition", "attachment; filename=\"reportes_diplomas.xlsx\"")
	}
	c.Ctx.Output.Header("Cache-Control", "no-store")
	c.Ctx.Output.SetStatus(http.StatusOK)
	_, _ = c.Ctx.ResponseWriter.Write(content)
}
