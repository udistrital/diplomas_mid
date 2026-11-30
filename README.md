# diplomas_mid

API MID para la gestión y generación de diplomas digitales de la Universidad Distrital Francisco José de Caldas.

## Especificaciones técnicas

- Go 1.25.
- Beego v2.3.10.
- Chromium para generar archivos PDF.
- Docker y Docker Compose para ejecución en contenedores.

## Variables de entorno

Configurar las variables definidas en [conf/app.conf](conf/app.conf) mediante el entorno. Docker Compose también puede leerlas desde un archivo `.env` local. El puerto debe coincidir con el asignado por infraestructura.

```shell
export DIPLOMAS_MID_HTTP_PORT="PUERTO_ASIGNADO"
export DIPLOMAS_MID_RUNMODE=dev
```

También se requieren las URLs de los servicios consumidos y la configuración AWS/S3 para las operaciones correspondientes. No versionar credenciales.

## Ejecución del proyecto

```shell
git clone -b develop https://github.com/udistrital/diplomas_mid.git
cd diplomas_mid
# Configurar las variables de entorno antes de iniciar.
go run .
```

Para consumir la API desde un frontend local, usar modo `dev`. En producción, CORS permite los subdominios institucionales.

## Ejecución con Docker

El Dockerfile está preparado para CI/CD. Requiere el binario `main` para Linux amd64 y el directorio `runtime/` con Chromium y sus bibliotecas, generados por el paso de compilación de [.drone.yml](.drone.yml).

Con esos recursos preparados:

```shell
docker compose up --build
```

## Pruebas

```shell
go vet ./...
go test ./...
go build ./...
```

## PDF para verificación por QR

`POST /v1/diplomas/verificacion/archivo` recibe `{"token":"<token QR>"}` y devuelve el PDF original (`application/pdf`, `Cache-Control: no-store`). El token es la autorización del documento: no requiere sesión del usuario y no acepta rutas S3 ni UUID suministrados por el cliente.

Antes de consultar S3, Diplomas valida el token mediante `/v1/qr/resolve` de Firma, usando `FIRMA_ELECTRONICA_MID_URL` existente (base `/api`). Exige repositorio `diplomas`, documento válido, firma/UUID coincidentes y hash SHA-256. Recupera un único PDF bajo el prefijo del UUID autorizado y comprueba su hash; Firma comprueba además RSA antes de entregarlo al cliente. No se exponen llaves ni credenciales AWS.

Respuestas: 400 entrada inválida; 403 QR no autorizado; 404 original ausente; 409 archivo ambiguo o alterado; 502 dependencia fallida; 504 tiempo agotado. No registrar tokens en logs. Firma requiere `DIPLOMAS_MID_URL` apuntando a este servicio y deja de necesitar bucket/permisos S3 para verificar. Desplegar ambos contratos de forma coordinada.

Para presentación pública de diplomas, el mismo endpoint acepta `Accept: application/json`: retorna `file` (PDF original en base64, exclusivamente para procesamiento entre servicios) y `metadatos` con `nombre_estudiante` y `titulo_otorgado`. Comprueba documento activo y UUID y obtiene datos del diploma registrado. Firma verifica RSA y transforma ese PDF en imagen pixelada antes de entregarla al frontend. El contrato PDF existente se conserva cuando no se solicita JSON.

Las rutas con parámetros usan identificador al final: `/v1/documento_digital/firmar/{id}`, `/v1/documento_digital/diploma/preview/{id}`, `/v1/ceremonias/firmas/{id}` y `/v1/ceremonias/programas/estudiantes/{programa_id}`. Desplegar coordinadamente CRUD, MID y cliente, y publicar ambos Swagger actualizados en gateway. Se sustituyen rutas previas con identificadores intermedios.
