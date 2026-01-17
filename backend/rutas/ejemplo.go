package rutas // rutas de tipo Handler

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"backend/dto"
)

// listar registro
func Ejemplo_get(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Método GET",
	})
}

// listar registro con parámetro
func Ejemplo_get_con_parametro(c *gin.Context) {
	fmt.Println(reflect.TypeOf(c.Param("id")))
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Método GET parámetros | id= " + c.Param("id"),
	})
}

// crear registro
/* func Ejemplo_post(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"estado":  "ok",
		"mensaje": "Método POST",
	})
} */

// crear registro con DTO
/*
	{
		"correo":"yo@cesarcansino.com",
		"password":"123456"
	}
*/
func Ejemplo_post(c *gin.Context) {
	var body dto.EjemploDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Error en el formato de datos",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"estado":  "ok",
		"mensaje": "Método POST con DTO",
		"data":    body,
	})
}

// actualizar registro se manda el id como parámetro
func Ejemplo_put(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Método PUT | id= " + c.Param("id"),
	})
}

// borrar registro se manda el id como parámetro
func Ejemplo_delete(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Método DELETE | id= " + c.Param("id"),
	})
}

// ejemplo querystring ?id=1&slug=ejemplo
func Ejemplo_querystring(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Método GET querystring | id= " + c.Query("id") + " | slug= " + c.Query("slug"),
	})
}

// subir archivo
func Ejemplo_upload(c *gin.Context) {
	file, err := c.FormFile("foto") // "foto" es el nombre del campo en el formulario
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Error al subir el archivo",
			"error":   err.Error(),
		})
		return
	}
	// Crear un nombre de archivo único con timestamp
	var extension = strings.Split(file.Filename, ".")[1]
	tiempo := strings.Split(time.Now().String(), " ")
	foto := string(tiempo[4][6:14]) + "." + extension
	var archivo string = "public/uploads/fotos/" + foto
	// Guardar el archivo en el servidor
	c.SaveUploadedFile(file, archivo)
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Archivo subido correctamente",
		"foto":    foto,
	})

}
