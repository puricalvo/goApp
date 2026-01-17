package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"backend/database"
	"backend/middleware"
	"backend/modelos"
	"backend/rutas"
)

func main() {
	//SetMode
	gin.SetMode(gin.ReleaseMode)

	//Inicializar Gin
	router := gin.Default()

	// cors
	router.Use(corsMiddleware())

	// Conectar a la base de datos
	if _, err := database.Connect(); err != nil {
		log.Fatalf("No se pudo conectar a la BD: %v", err)
	}
	defer database.Close()

	// ejecutamos las migraciones
	if err := modelos.Migraciones(); err != nil {
		log.Fatalf("Migraciones fallaron: %v", err)
	}

	// archivos estaticos
	router.Static("/public", "./public")

	// Pagína Principal
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hola Mundo desde Gin Framework co GROM ORMS",
			"date":    time.Now(),
		})
	})
	// custom error 404
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"estado":  "error",
			"mensaje": "Recurso no encontrado!!!",
		})
	})

	// rutas API
	var prefijo = "/api/v1/"
	router.GET(prefijo+"ejemplo", rutas.Ejemplo_get)                     // listar registro
	router.GET(prefijo+"ejemplo/:id", rutas.Ejemplo_get_con_parametro)   // listar registro con parámetro
	router.POST(prefijo+"ejemplo", rutas.Ejemplo_post)                   // crear registro
	router.PUT(prefijo+"ejemplo/:id", rutas.Ejemplo_put)                 // actualizar registro
	router.DELETE(prefijo+"ejemplo/:id", rutas.Ejemplo_delete)           // borrar registro
	router.GET(prefijo+"ejemplo-querystring", rutas.Ejemplo_querystring) // listar registro con querystring
	router.POST(prefijo+"upload", rutas.Ejemplo_upload)                  // subir archivo

	// rutas para categorías
	router.GET(prefijo+"categorias", rutas.Categoria_get)                                            // listar categorías
	router.GET(prefijo+"categorias/:id", rutas.Categoria_get_parametros)                             // listar categorías con parámetro
	router.POST(prefijo+"categorias", middleware.ValidarJWTMiddleware, rutas.Categoria_post)         // crear registro de categoría
	router.PUT(prefijo+"categorias/:id", middleware.ValidarJWTMiddleware, rutas.Categoria_put)       // actualizar registro de categoría
	router.DELETE(prefijo+"categorias/:id", middleware.ValidarJWTMiddleware, rutas.Categoria_delete) // eliminar registro de categoría

	// rutas para recetas
	router.GET(prefijo+"recetas", rutas.Receta_get)                                            // listar recetas
	router.GET(prefijo+"recetas/:id", rutas.Receta_get_parametros)                             // listar recetas con parametros
	router.POST(prefijo+"recetas", middleware.ValidarJWTMiddleware, rutas.Receta_post)         // crear receta
	router.PUT(prefijo+"recetas/:id", middleware.ValidarJWTMiddleware, rutas.Receta_put)       // actualizar receta
	router.DELETE(prefijo+"recetas/:id", middleware.ValidarJWTMiddleware, rutas.Receta_delete) // eliminar receta

	// ruta para contactanos
	router.POST(prefijo+"contactanos", rutas.Contactanos_post) // crear registro de contactanos

	// rutas para seguridad de usuarios
	router.POST(prefijo+"seguridad/registro", rutas.Seguridad_registro)               // registro de usuario
	router.GET(prefijo+"seguridad/verificacion/:token", rutas.Seguridad_verificacion) // listar nuevo token

	// ruta para el login
	router.POST(prefijo+"seguridad/login", rutas.Seguridad_login) // login de usuario

	// rutas recetas-helpers son para utilizar en el framework
	router.GET(prefijo+"recetas-helpers/usuarios/:id", middleware.ValidarJWTMiddleware, rutas.Receta_Helper_Usuario) // listar recetas de un usuario por el id
	router.GET(prefijo+"recetas-helpers/home", rutas.Receta_Helper_Home)                                             // listar las tres ultimas recetas
	router.GET(prefijo+"recetas-helpers/slug/:slug", rutas.Receta_Helper_Slug)                                       // listar receta por el slug para mostrar detalle receta
	router.GET(prefijo+"recetas-helpers/buscador", rutas.Receta_Helper_Buscador)                                     // listar receta para el buscador
	router.POST(prefijo+"recetas-helpers/foto", rutas.Receta_Helper_Editar_Foto)                                     // editar la foto

	//ejecución
	router.Run(":" + os.Getenv("PORT"))
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
