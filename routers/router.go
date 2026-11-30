package routers

import (
	beego "github.com/beego/beego/v2/server/web"

	"github.com/udistrital/diplomas_mid/controllers"
)

func init() {
	api := beego.NewNamespace("/v1",
		beego.NSNamespace("/documento_digital",
			beego.NSRouter("/diploma/preview/:id", &controllers.DiplomaPreviewController{}, "get:Generar;post:Preparar"),
			beego.NSRouter("/firmar/:id", &controllers.FirmaDiplomaController{}, "post:Firmar"),
			beego.NSRouter("/firma/:id", &controllers.FirmaDiplomaController{}, "delete:Anular"),
		),
		beego.NSNamespace("/diplomas",
			beego.NSRouter("/verificacion/archivo", &controllers.DiplomaVerificacionController{}, "post:Archivo"),
			beego.NSRouter("/periodos-academicos", &controllers.EstudianteGradoController{}, "get:PeriodosAcademicos"),
			beego.NSRouter("/estudiantes-aprobados", &controllers.EstudianteGradoController{}, "get:AprobadosPorFacultad"),
			beego.NSRouter("/estudiantes-aprobados/documentos", &controllers.EstudianteGradoController{}, "post:CrearDocumentosAprobados"),
			beego.NSRouter("/registro-control/archivo", &controllers.DiplomasZIPController{}, "get:Descargar"),
			beego.NSRouter("/registro-control/opciones", &controllers.DiplomasZIPController{}, "get:Opciones"),
		),
		beego.NSNamespace("/firmantes",
			beego.NSRouter("/rol-activo", &controllers.FirmanteController{}, "get:RolActivo"),
			beego.NSRouter("/firma", &controllers.FirmaFirmanteController{}, "post:SubirFirma"),
		),
		beego.NSNamespace("/ceremonias",
			beego.NSRouter("/", &controllers.CeremoniaController{}, "get:Listar;post:Crear"),
			beego.NSRouter("/parametrizacion-registro", &controllers.CeremoniaController{}, "get:ObtenerParametrizacionRegistro;post:GuardarParametrizacionRegistro"),
			beego.NSRouter("/programas/estudiantes/:programa_id", &controllers.CeremoniaController{}, "get:EstudiantesPrograma"),
			beego.NSRouter("/decano", &controllers.CeremoniaController{}, "get:ListarDecano"),
			beego.NSRouter("/secretaria-general", &controllers.CeremoniaController{}, "get:ListarSecretariaGeneral"),
			beego.NSRouter("/rector", &controllers.CeremoniaController{}, "get:ListarRector"),
			beego.NSRouter("/firmas/:id", &controllers.CeremoniaController{}, "get:ListarFirmas;post:FirmarMasivamente"),
			beego.NSRouter("/firmas-decano/:id", &controllers.CeremoniaController{}, "get:ListarFirmasDecano;post:FirmarMasivamenteDecano"),
			beego.NSRouter("/firmas-secretaria-general/:id", &controllers.CeremoniaController{}, "get:ListarFirmasSecretariaGeneral;post:FirmarMasivamenteSecretariaGeneral"),
			beego.NSRouter("/firmas-rector/:id", &controllers.CeremoniaController{}, "get:ListarFirmasRector;post:FirmarMasivamenteRector"),
			beego.NSRouter("/asignar/:id", &controllers.CeremoniaController{}, "post:Asignar"),
			beego.NSRouter("/programa/:id", &controllers.CeremoniaController{}, "delete:QuitarPrograma"),
			beego.NSRouter("/:id", &controllers.CeremoniaController{}, "put:Actualizar;delete:Eliminar"),
		),
	)

	beego.AddNamespace(api)
}
