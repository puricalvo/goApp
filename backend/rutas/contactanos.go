package rutas

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"backend/database"
	"backend/dto"
	"backend/modelos"
	"backend/utilidades"
)

func Contactanos_post(c *gin.Context) {
	var body dto.ContactanosDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrio un error al procesar la solicitud" + err.Error(),
		})
		return
	}
	// creamos el registro
	datos := modelos.Contacto{
		Nombre:   body.Nombre,
		Correo:   body.Correo,
		Telefono: body.Telefono,
		Mensaje:  body.Mensaje,
		Fecha:    time.Now(),
	}
	// guardar en la base de datos
	database.Database.Save(&datos)
	// enviamos el correo
	var mensaje = "<h1>Mensaje recibido</h1><ul></ul<li><strong>Nombre:</strong> " + body.Nombre + "</li><li><strong>E-Mail:</strong> " + body.Correo + "</li><li><strong>Teléfono:</strong> " + body.Telefono + "</li><li><strong>Mensaje:</strong> " + body.Mensaje + "</li></ul>"
	utilidades.EnviarCorreo(body.Correo, "Hemos recibido tu mensaje", mensaje)
	// retornamo
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Se creó el registro exitosamente",
	})

}
