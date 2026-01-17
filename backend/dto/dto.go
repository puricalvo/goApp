package dto

type EjemploDto struct {
	Correo   string `json:"correo"`
	Password string `json:"password"`
}

// request DTO de Categorías
type CategoriaDto struct {
	Nombre string `json:"nombre" binding:"required"`
}

// request DTO de Recetas
type RecetaDto struct {
	Nombre      string `json:"nombre" binding:"required"`
	Tiempo      string `json:"tiempo" binding:"required"`
	Descripcion string `json:"descripcion" binding:"required"`
	CategoriaId uint   `json:"categoria_id" binding:"required"`
}

type ContactanosDto struct {
	Nombre   string `json:"nombre" binding:"required"`
	Correo   string `json:"correo" binding:"required,email"` // OJO no le pongamos espacios después de la coma del require si no fallara
	Telefono string `json:"telefono" binding:"required"`
	Mensaje  string `json:"mensaje" binding:"required"`
}

type UsuarioDto struct {
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Password string `json:"password"`
}

type LoginDto struct {
	Correo   string `json:"correo"`
	Password string `json:"password"`
}

// response  de Recetas
type RecetaResponse struct {
	Id          uint   `json:"id"`
	Nombre      string `json:"nombre"`
	Slug        string `json:"slug"`
	CategoriaId uint   `json:"categoria_id"`
	Categoria   string `json:"categoria"`
	UsuarioId   uint   `json:"usuario_id"`
	Usuario     string `json:"usuario"`
	Tiempo      string `json:"tiempo"`
	Descripcion string `json:"descripcion"`
	Foto        string `json:"foto"`
	Fecha       string `json:"fecha"`
}

type RecetasResponse []RecetaResponse
