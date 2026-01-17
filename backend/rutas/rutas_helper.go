package rutas

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"backend/database"
	"backend/dto"
	"backend/modelos"
)

func Receta_Helper_Home(c *gin.Context) {
	// hacer la consulta a la base de datos
	datos := modelos.Recetas{}
	database.Database.Preload("Categoria").Preload("Usuario").Order("id desc").Limit(3).Find(&datos) // SELECT id, nombre, slug FROM recetas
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

func Receta_Helper_Usuario(c *gin.Context) {
	// obtenemos y formateamos el id
	usuario_id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	// validar que el usuario existe
	userExiste := modelos.Usuario{}
	if errUsuario := database.Database.First(&userExiste, usuario_id); errUsuario.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Recurso no disponible usuario no existe " + errUsuario.Error.Error(),
		})
		return
	}

	// hacer la consulta a la base de datos
	datos := modelos.Recetas{}
	database.Database.Where(&modelos.Receta{UsuarioID: uint(usuario_id)}).Preload("Categoria").Preload("Usuario").Order("id desc").Find(&datos) // SELECT id, nombre, slug FROM recetas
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

func Receta_Helper_Slug(c *gin.Context) {
	dato := modelos.Recetas{}
	database.Database.Where(&modelos.Receta{Slug: c.Param("slug")}).Preload("Categoria").Preload("Usuario").Find(&dato)
	if len(dato) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Recurso no disponible, El Slug ingresado no es válido ",
		})
		return
	}

	// Obtenemos la URL del projecto
	// Obtenemos la URL del projecto
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	// formateamos la fecha
	fecha := fmt.Sprintf("%d/%02d/%02d", dato[0].Fecha.Day(), dato[0].Fecha.Month(), dato[0].Fecha.Year())
	// formateamos la foto
	foto := scheme + "://" + c.Request.Host + "/public/uploads/recetas/" + dato[0].Foto
	c.JSON(http.StatusOK, dto.RecetaResponse{
		Id:          dato[0].Id,
		Nombre:      dato[0].Nombre,
		Slug:        dato[0].Slug,
		CategoriaId: dato[0].CategoriaID,
		Categoria:   dato[0].Categoria.Nombre,
		UsuarioId:   dato[0].UsuarioID,
		Usuario:     dato[0].Usuario.Nombre,
		Tiempo:      dato[0].Tiempo,
		Descripcion: dato[0].Descripcion,
		Foto:        foto,
		Fecha:       fecha,
	})
}

func Receta_Helper_Buscador(c *gin.Context) {
	categoria_id, _ := strconv.ParseUint(c.Query("categoria_id"), 10, 64)
	cat := modelos.Categoria{}
	if errCategoria := database.Database.First(&cat, categoria_id); errCategoria.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":  "error",
			"mensaje": "Recurso no disponible, La categoría informada no es válida",
		})
		return
	}
	// hacer la consulta a la base de datos
	datos := modelos.Recetas{}
	database.Database.Where("nombre Like ?", "%"+c.Query("search")+"%").Where(&modelos.Receta{CategoriaID: uint(categoria_id)}).Preload("Categoria").Preload("Usuario").Order("id desc").Find(&datos) // SELECT id, nombre, slug FROM recetas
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

func Receta_Helper_Editar_Foto(c *gin.Context) {
	// validamos el formato del archivo foto
	file, err := c.FormFile("foto") // "foto" es el nombre del campo en el formulario
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Error al subir el archivo",
			"error":   err.Error(),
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
	// validamos los campos
	errorValidacion := map[string][]string{}

	if strings.TrimSpace((c.PostForm("receta_id"))) == "" {
		errorValidacion["receta_id"] = append(errorValidacion["receta_id"], "El receta_id es obligatorio")
	}

	if len(errorValidacion) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Error de validación",
			"errores": errorValidacion,
		})
		return
	}
	// validar receta_id exista en la base de datos
	receta := modelos.Receta{}
	if errReceta := database.Database.First(&receta, c.PostForm("receta_id")); errReceta.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "La receta informada no existe",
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

	// borrar la foto
	borrar := "public/uploads/recetas/" + receta.Foto
	e := os.Remove(borrar)
	if e != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud, no se pudo borrar la foto",
			"error":   e.Error(),
		})
		return
	}
	// editamos el registro
	receta.Foto = foto
	database.Database.Save(&receta)
	// retornamos
	c.JSON(http.StatusOK, gin.H{
		"estado":  "ok",
		"mensaje": "Se modificó el registro exitosamente",
	})

}
