package modelos

import (
	"fmt"
	"time"

	"backend/database"
)

// Aquí van los modelos de datos para GORM ORM
type Categoria struct { // este es el que se tiene que migrar, ojo pestaña caja

	Id     uint   `json:"id"` // bidint
	Nombre string `gorm:"type:varchar(100)" json:"nombre"`
	Slug   string `gorm:"type:varchar(100)" json:"slug"`
}

type Categorias []Categoria

type Receta struct { // este es el que se tiene que migrar, ojo pestaña caja

	Id          uint      `json:"id"` // bidint
	CategoriaID uint      `json:"categoria_id"`
	Categoria   Categoria `json:"categoria"`
	UsuarioID   uint      `json:"usuario_id"`
	Usuario     Usuario   `json:"usuario"`
	Nombre      string    `gorm:"type:varchar(100)" json:"nombre"`
	Slug        string    `gorm:"type:varchar(100)" json:"slug"`
	Tiempo      string    `gorm:"type:varchar(100)" json:"tiempo"`
	Foto        string    `gorm:"type:varchar(100)" json:"foto"`
	Descripcion string    `json:"Descripcion"`
	Fecha       time.Time `json:"fecha"`
}
type Recetas []Receta

type Contacto struct { // este es el que se tiene que migrar, ojo pestaña caja

	Id       uint      `json:"id"` // bidint
	Nombre   string    `gorm:"type:varchar(100)" json:"nombre"`
	Correo   string    `gorm:"type:varchar(100)" json:"correo"`
	Telefono string    `gorm:"type:varchar(100)" json:"telefono"`
	Mensaje  string    `json:"mensaje"`
	Fecha    time.Time `json:"fecha"`
}
type Contactos []Contacto

type Estado struct { // este es el que se tiene que migrar, ojo pestaña caja
	Id     uint   `json:"id"` // bidint
	Nombre string `gorm:"type:varchar(100)" json:"nombre"`
}

type Estados []Estado

type Usuario struct { // este es el que se tiene que migrar, ojo pestaña caja
	Id       uint      `json:"id"` // bidint
	EstadoID uint      `json:"estado_id"`
	Estado   Estado    `json:"estado"`
	Nombre   string    `gorm:"type:varchar(100)" json:"nombre"`
	Correo   string    `gorm:"type:varchar(100)" json:"correo"`
	Password string    `gorm:"type:varchar(255)" json:"password"`
	Token    string    `gorm:"type:varchar(255)" json:"token"`
	Fecha    time.Time `json:"fecha"`
}

type Usuarios []Usuario

// Migraciones ejecuta las migraciones y devuelve error si algo falla
func Migraciones() error {
	if database.Database == nil {
		return fmt.Errorf("database no conectada")
	}
	if err := database.Database.AutoMigrate(&Categoria{}, &Receta{}, &Contacto{}, &Estado{}, &Usuario{}); err != nil {
		return err
	}
	return nil
}
