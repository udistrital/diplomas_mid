package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/udistrital/utils_oas/v2/request"
)

var ErrDiplomaQRNotAuthorized = errors.New("QR de diploma no autorizado")

var ErrDiplomaOriginalNotFound = errors.New("PDF original no encontrado")
var uuidDiploma = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type DiplomaVerificacionDatos struct {
	NombreEstudiante string `json:"nombre_estudiante"`
	TituloOtorgado   string `json:"titulo_otorgado"`
}

// RecuperarDiplomaVerificacion solo acepta un QR autorizado por Firma.
// /qr/resolve consulta metadatos y nunca llama a este endpoint.
func RecuperarDiplomaVerificacion(ctx context.Context, token string, datos ...*DiplomaVerificacionDatos) ([]byte, error) {
	if strings.TrimSpace(token) == "" || len(token) > 16384 {
		return nil, ErrInvalidInput
	}
	base := strings.TrimRight(firmaElectronicaMidURL(), "/")
	endpoint, err := url.Parse(base)
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, fmt.Errorf("%w: URL de Firma inválida", ErrExternalService)
	}
	var resolved struct {
		Status string `json:"Status"`
		Res    struct {
			Repositorio string `json:"repositorio_documental"`
			UUID        string `json:"uuid_documento"`
			FirmaID     string `json:"firma_id"`
			DocumentoID string `json:"documento_id"`
			Hash        string `json:"hash_sha256"`
		} `json:"res"`
	}
	status, err := request.PostWithContext(ctx, base+"/v1/qr/resolve", map[string]string{"token": token}, &resolved)
	if status == 400 || status == 401 || status == 403 || status == 404 {
		return nil, ErrDiplomaQRNotAuthorized
	}
	if err != nil || status != 200 {
		return nil, fmt.Errorf("%w: no fue posible autorizar QR con Firma", ErrExternalService)
	}
	metadata := resolved.Res
	id, idErr := strconv.ParseInt(metadata.DocumentoID, 10, 64)
	hash, hashErr := hex.DecodeString(metadata.Hash)
	if resolved.Status != "200" || metadata.Repositorio != "diplomas" || !uuidDiploma.MatchString(metadata.UUID) || metadata.FirmaID != metadata.UUID || idErr != nil || id <= 0 || hashErr != nil || len(hash) != sha256.Size {
		return nil, ErrDiplomaQRNotAuthorized
	}
	client, err := nuevoClienteS3(ctx)
	if err != nil {
		return nil, err
	}
	prefix := "diplomas/" + metadata.UUID + "/"
	listing, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(diplomasS3Bucket()), Prefix: aws.String(prefix), MaxKeys: aws.Int32(2)})
	if err != nil {
		return nil, fmt.Errorf("%w: no fue posible consultar original S3", ErrExternalService)
	}
	keys := []string{}
	for _, object := range listing.Contents {
		key := aws.ToString(object.Key)
		if strings.HasPrefix(key, prefix) && strings.HasSuffix(strings.ToLower(key), ".pdf") {
			keys = append(keys, key)
		}
	}
	if aws.ToBool(listing.IsTruncated) || len(keys) > 1 {
		return nil, fmt.Errorf("%w: más de un archivo asociado al diploma", ErrInvalidState)
	}
	if len(keys) == 0 {
		return nil, ErrDiplomaOriginalNotFound
	}
	object, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(diplomasS3Bucket()), Key: aws.String(keys[0])})
	if err != nil {
		return nil, fmt.Errorf("%w: no fue posible recuperar original S3", ErrExternalService)
	}
	defer object.Body.Close()
	binary, err := io.ReadAll(object.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: lectura de original incompleta", ErrExternalService)
	}
	actual := sha256.Sum256(binary)
	if !strings.HasPrefix(string(binary), "%PDF-") || !strings.EqualFold(hex.EncodeToString(actual[:]), metadata.Hash) {
		return nil, fmt.Errorf("%w: PDF original no coincide con metadatos", ErrInvalidState)
	}
	if len(datos) > 0 && datos[0] != nil {
		documento, err := consultarDocumentoDigital(ctx, id)
		if err != nil {
			return nil, err
		}
		if documento.ID != id || !documento.Activo || documento.UUIDDocumento == nil || *documento.UUIDDocumento != metadata.UUID {
			return nil, ErrDiplomaQRNotAuthorized
		}
		nombre, titulo := documento.NombreEstudiante, documento.TituloOtorgado
		diploma, err := buscarDiplomaDigitalExistente(ctx, id)
		if err != nil {
			return nil, err
		}
		if diploma != nil {
			nombre = defaultString(diploma.NombreEstudiante, nombre)
			titulo = defaultString(diploma.TituloOtorgado, titulo)
		}
		if strings.TrimSpace(nombre) == "" || strings.TrimSpace(titulo) == "" {
			return nil, fmt.Errorf("%w: diploma sin nombre o título", ErrInvalidState)
		}
		*datos[0] = DiplomaVerificacionDatos{NombreEstudiante: nombre, TituloOtorgado: titulo}
	}
	return binary, nil
}
