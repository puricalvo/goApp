package rutas

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gosimple/slug" //go get gihub.com/gtsimple/sug

	"backend/database"
	"backend/dto"
	"backend/modelos"
)

/* func Receta_get(c *gin.Context) {
	datos := modelos.Recetas{}
	database.Database.Preload("Categoria").Order("id desc").Find(&datos) // SELECT id, nombre, slug FROM recetas
	c.JSON(http.StatusOK, datos)
} */

func Receta_get(c *gin.Context) {
	datos := modelos.Recetas{}
	database.Database.Preload("Categoria").Preload("Usuario").Order("id desc").Find(&datos) // SELECT id, nombre, slug FROM recetas
	var arreglo = dto.RecetasResponse{}

	// Obtenemos la URL del projecto
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}

	for _, dato := range datos {
		// formateamos la fecha
		fecha := fmt.Sprintf("%d/%02d/%02d", dato.Fecha.Day(), dato.Fecha.Month(), dato.Fecha.Year())
		// formateamos la foto
		foto := scheme + "://" + c.Request.Host + "/public/uploads/recetas/" + dato.Foto
		// asignamos los datos al arreglo de respuesta
		arreglo = append(arreglo, dto.RecetaResponse{
			Id:          dato.Id,
			Nombre:      dato.Nombre,
			Slug:        dato.Slug,
			CategoriaId: dato.CategoriaID,
			Categoria:   dato.Categoria.Nombre,
			UsuarioId:   dato.UsuarioID,
			Usuario:     dato.Usuario.Nombre,
			Tiempo:      dato.Tiempo,
			Descripcion: dato.Descripcion,
			Foto:        foto,
			Fecha:       fecha,
		})
	}
	c.JSON(http.StatusOK, arreglo)
}

func Receta_get_parametros(c *gin.Context) {
	id := c.Param("id")
	dato := modelos.Receta{}
	result := database.Database.Preload("Categoria").Preload("Usuario").First(&dato, id) // SELECT * FROM Recetas WHERE id = ?
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"estado": "error", "mensaje": "Receta no encontrada"})
		return
	} else {
		// Obtenemos la URL del projecto
		scheme := "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
		// formateamos la fecha
		fecha := fmt.Sprintf("%d/%02d/%02d", dato.Fecha.Day(), dato.Fecha.Month(), dato.Fecha.Year())
		// formateamos la foto
		foto := scheme + "://" + c.Request.Host + "/public/uploads/recetas/" + dato.Foto
		c.JSON(http.StatusOK, dto.RecetaResponse{
			Id:          dato.Id,
			Nombre:      dato.Nombre,
			Slug:        dato.Slug,
			CategoriaId: dato.CategoriaID,
			Categoria:   dato.Categoria.Nombre,
			UsuarioId:   dato.UsuarioID,
			Usuario:     dato.Usuario.Nombre,
			Tiempo:      dato.Tiempo,
			Descripcion: dato.Descripcion,
			Foto:        foto,
			Fecha:       fecha,
		})
	}
}

func Receta_post(c *gin.Context) {
	file, err := c.FormFile("foto") // "foto" es el nombre del campo en el formulario
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Error al subir el archivo",
			"error":   err.Error(),
		})
		return
	}
	// validamos los campos
	errorValidacion := map[string][]string{}
	if utf8.RuneCountInString((c.PostForm("nombre"))) > 50 {
		errorValidacion["nombre"] = append(errorValidacion["nombre"], "El nombre no debe exceder los 50 caracteres")
	}
	if strings.TrimSpace((c.PostForm("nombre"))) == "" {
		errorValidacion["nombre"] = append(errorValidacion["nombre"], "El nombre es obligatorio")
	}
	if strings.TrimSpace((c.PostForm("categoria_id"))) == "" {
		errorValidacion["categoria_id"] = append(errorValidacion["categoria_id"], "El categoría_id es obligatorio")
	}
	if strings.TrimSpace((c.PostForm("usuario_id"))) == "" {
		errorValidacion["usuario_id"] = append(errorValidacion["usuario_id"], "El usuario_id es obligatorio")
	}
	if strings.TrimSpace((c.PostForm("tiempo"))) == "" {
		errorValidacion["tiempo"] = append(errorValidacion["tiempo"], "El tiempo es obligatorio")
	}
	if strings.TrimSpace((c.PostForm("descripcion"))) == "" {
		errorValidacion["descripcion"] = append(errorValidacion["descripcion"], "El descripción es obligatorio")
	}
	if len(errorValidacion) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Error de validación",
			"errores": errorValidacion,
		})
		return
	}
	// validar el mimetype de foto
	//fmt.Println(file.Header["Content-Type"][0])
	if file.Header["Content-Type"][0] != "image/jpeg" && file.Header["Content-Type"][0] != "image/png" {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El archivo debe ser una imagen jpg o png",
		})
		return
	}
	// validamos que exista la categoría por id
	catExiste := modelos.Categoria{}
	result := database.Database.First(&catExiste, c.PostForm("categoria_id"))
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"estado": "error", "mensaje": "Categoría no encontrada"})
		return
	}
	// validamos que exista el usuario por id
	userExiste := modelos.Usuario{}
	if err := database.Database.First(&userExiste, c.PostForm("usuario_id")); err.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Recurso no disponible usuario no existe " + err.Error.Error(),
		})
		return
	}
	// validar si el nombre ya existe de la receta
	existe := modelos.Recetas{}
	database.Database.Where(&modelos.Receta{Nombre: c.PostForm("nombre")}).First(&existe)
	if len(existe) >= 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El nombre de la receta ya existe " + c.PostForm("nombre"),
		})
		return
	}
	// Crear un nombre de archivo único
	var extension = strings.Split(file.Filename, ".")[1]
	tiempo := strings.Split(time.Now().String(), " ")
	foto := string(tiempo[4][6:14]) + "." + extension
	var archivo string = "public/uploads/recetas/" + foto
	// Guardar el archivo en el servidor
	c.SaveUploadedFile(file, archivo)
	// refundicion o cast o casteo de string a uint
	categoria_id, _ := strconv.ParseUint(c.PostForm("categoria_id"), 10, 64)
	usuario_id, _ := strconv.ParseUint(c.PostForm("usuario_id"), 10, 64)

	// crear el registro
	datos := modelos.Receta{
		CategoriaID: uint(categoria_id),
		UsuarioID:   uint(usuario_id),
		Nombre:      c.PostForm("nombre"),
		Slug:        slug.Make(c.PostForm("nombre")),
		Tiempo:      c.PostForm("tiempo"),
		Descripcion: c.PostForm("descripcion"),
		Foto:        foto,
		Fecha:       time.Now(),
	}
	database.Database.Save(&datos)

	// retornamo
	c.JSON(http.StatusCreated, gin.H{
		"estado":  "ok",
		"mensaje": "Se creó el registro exitosamente",
	})

}

func Receta_put(c *gin.Context) {
	// obtener los datos del Json Request
	var body dto.RecetaDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud",
		})
		return
	}
	// obtener el id
	id := c.Param("id")
	// validamos que exista la receta por id
	dato := modelos.Receta{}
	if err := database.Database.First(&dato, id); err.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud, receta no encontrada",
		})
		return
	}
	// editar el registro
	dato.Nombre = body.Nombre
	dato.Slug = slug.Make(body.Nombre)
	dato.Tiempo = body.Tiempo
	dato.Descripcion = body.Descripcion
	dato.CategoriaID = body.CategoriaId
	database.Database.Save(&dato)
	// guardar en la base de datos
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Se actualizó el registro exitosamente",
	})
}

func Receta_delete(c *gin.Context) {
	// obtener el id
	id := c.Param("id")
	// validamos que exista la receta por id
	dato := modelos.Receta{}
	if err := database.Database.First(&dato, id); err.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud",
		})
		return
	}
	// borrar la foto
	borrar := "public/uploads/recetas/" + dato.Foto
	err := os.Remove(borrar)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud, no se pudo borrar la foto",
			"error":   err.Error(),
		})
		return
	}
	// eliminar el registro
	database.Database.Delete(&dato)
	// retornamos
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Se eliminó el registro exitosamente",
	})
}
