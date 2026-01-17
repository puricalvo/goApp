package rutas

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gosimple/slug" //go get gihub.com/gtsimple/sug

	"backend/database"
	"backend/dto"
	"backend/modelos"
)

func Categoria_get(c *gin.Context) {
	datos := modelos.Categorias{}
	database.Database.Order("id desc").Find(&datos) // SELECT id, nombre, slug FROM categorias
	c.JSON(http.StatusOK, datos)
}

func Categoria_get_parametros(c *gin.Context) {
	id := c.Param("id")
	datos := modelos.Categoria{}
	result := database.Database.First(&datos, id) // SELECT * FROM categorias WHERE id = ?
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"estado": "error", "mensaje": "Categoría no encontrada"})
		return
	}
	c.JSON(http.StatusOK, datos)
}

func Categoria_post(c *gin.Context) {
	var body dto.CategoriaDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrio un error al procesar la solicitud",
		})
		return
	}
	// validar si el nombre ya existe
	existe := modelos.Categorias{}
	database.Database.Where(&modelos.Categoria{Nombre: body.Nombre}).First(&existe)
	if len(existe) >= 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El nombre de la categoría ya existe " + body.Nombre,
		})
		return
	}
	// crear el registro
	datos := modelos.Categoria{
		Nombre: body.Nombre,
		Slug:   slug.Make(body.Nombre),
	}
	database.Database.Save(&datos)
	// guardar en la base de datos
	c.JSON(http.StatusCreated, gin.H{
		"estado":  "ok",
		"mensaje": "Se creo el registro exitosamente",
		"data":    datos,
	})
}

func Categoria_put(c *gin.Context) {
	var body dto.CategoriaDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrio un error al procesar la solicitud",
		})
		return
	}
	// obtener el id
	id := c.Param("id")
	// validamos que exista la categoria por id
	datos := modelos.Categoria{}
	if err := database.Database.First(&datos, id); err.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrio un error al procesar la solicitud, categoría no encontrada",
		})
		return
	}
	// editar el registro
	datos.Nombre = body.Nombre
	datos.Slug = slug.Make(body.Nombre)
	database.Database.Save(&datos)
	// guardar en la base de datos
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Se actualizo el registro exitosamente",
		"data":    datos,
	})
}

func Categoria_delete(c *gin.Context) {
	// obtener el id
	id := c.Param("id")
	// validamos que exista la categoria por id
	datos := modelos.Categoria{}
	if err := database.Database.First(&datos, id); err.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrio un error al procesar la solicitud, categoría no encontrada",
		})
		return
	}
	// validamos si existen recetas asociadas a la categoría_id
	categoria_id, _ := strconv.ParseUint(id, 10, 64)
	existe := modelos.Recetas{}
	database.Database.Where(&modelos.Receta{CategoriaID: uint(categoria_id)}).First(&existe)
	if len(existe) >= 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "No se puede borrar la categoria porque existe en una receta ",
		})
		return
	}
	// eliminar el registro
	database.Database.Delete(&datos)
	// retornamos respuesta
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Se eliminó el registro exitosamente",
	})
}
