package rutas

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"backend/database"
	"backend/dto"
	"backend/jwt"
	"backend/modelos"
	"backend/utilidades"
	"backend/validaciones"
)

func Seguridad_registro(c *gin.Context) {
	var body dto.UsuarioDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud" + err.Error(),
		})
		return
	}
	if len(body.Nombre) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El nombre es obligatorio",
		})
		return
	}
	if len(body.Correo) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El correo es obligatorio",
		})
		return
	}
	if validaciones.Regex_correo.FindStringSubmatch(body.Correo) == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El formato del correo es inválido",
		})
		return
	}
	if len(body.Password) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El password es obligatorio",
		})
		return
	}
	// validamos que el correo no exista en la base de datos
	existe := modelos.Usuarios{}
	database.Database.Where(&modelos.Usuario{Correo: body.Correo}).First(&existe)
	if len(existe) >= 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El correo " + body.Correo + " ya está registrado",
		})
		return
	}
	// generamos el hasj con bcrypt
	costo := 10
	bytes, err := bcrypt.GenerateFromPassword([]byte(body.Password), costo)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud" + err.Error(),
		})
		return
	}
	// generamos un Token
	token := uuid.New().String()
	// creamos el registro en la base de datos
	save := modelos.Usuario{
		Nombre:   body.Nombre,
		Correo:   body.Correo,
		Password: string(bytes),
		EstadoID: 2, // No activo
		Token:    token,
		Fecha:    time.Now(),
	}
	database.Database.Save(&save)
	// enviamos el correo de confirmación
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	url := scheme + "://" + c.Request.Host + "/api/v1/seguridad/verificacion/" + token
	var mensaje = "<h1>Confirma tu correo electrónico</h1>Hola " + body.Nombre + " <p>Para completar tu registro, por favor haz clic en el siguiente enlace:</p><a href='" + url + "'>" + url + "</a>"
	utilidades.EnviarCorreo(body.Correo, "Confirma tu correo electrónico", mensaje)
	// retornamos el resultado
	c.JSON(http.StatusCreated, gin.H{
		"estado":  "ok",
		"mensaje": "Usuario registrado exitosamente",
	})

}
func Seguridad_verificacion(c *gin.Context) {
	token := c.Param("token")

	//preguntamos si existe correo
	datos := modelos.Usuarios{}
	database.Database.Where(&modelos.Usuario{Token: token, EstadoID: 2}).Find(&datos)
	if len(datos) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"estado":        "error",
			"mensaje":       "Recurso no disponible",
			"errorOpcional": "No existe el token " + token + " para un usuario no activo",
		})
		return
	}
	//modificamos el registro
	datos[0].Token = ""
	datos[0].EstadoID = 1
	database.Database.Save(&datos)

	//retornamos
	c.Redirect(http.StatusMovedPermanently, os.Getenv("RUTA_FRONTEND"))
}

func Seguridad_login(c *gin.Context) {
	var body dto.LoginDto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Ocurrió un error al procesar la solicitud" + err.Error(),
		})
		return
	}
	// validaciones
	if len(body.Correo) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El correo es obligatorio",
		})
		return
	}
	if validaciones.Regex_correo.FindStringSubmatch(body.Correo) == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El formato del correo es inválido",
		})
		return
	}
	if len(body.Password) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El password es obligatorio",
		})
		return
	}
	// validamos que el correo no exista en la base de datos
	usuario := modelos.Usuarios{}
	database.Database.Where(&modelos.Usuario{Correo: body.Correo, EstadoID: 1}).First(&usuario)
	if len(usuario) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "Las credenciales no son válidas | el usuario se encontró pero no está activo",
		})
		return
	}
	// usamos bcrypt para comparar el password
	passwordBytes := []byte(body.Password)
	passwordBD := []byte(usuario[0].Password)
	errPassword := bcrypt.CompareHashAndPassword(passwordBD, passwordBytes)
	if errPassword != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"estado":  "error",
			"mensaje": "El correo o password son incorrectos",
		})
		return
	} else {
		jwtKey, errJWT := jwt.GenerarJWT(usuario[0].Correo, usuario[0].Nombre, usuario[0].Id)
		if errJWT != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"estado":  "error",
				"mensaje": "Ocurrió un error al intentar general el token" + errJWT.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":     usuario[0].Id,
			"nombre": usuario[0].Nombre,
			"token":  jwtKey,
		})
	}

}
