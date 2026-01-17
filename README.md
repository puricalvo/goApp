
# GoApp

Aplicación web desarrollada como proyecto final del curso, compuesta por un **frontend** y un **backend** separados dentro del mismo repositorio.

## 🛠️ Tecnologías utilizadas

### Frontend

* Vue 3
* Vite
* Axios
* Vue Router

### Backend

* Go (Golang)
* Fresh framework
* MySQL
* JWT (autenticación)

## 📁 Estructura del proyecto

---
```
goApp/
├── backend/
│   ├── src/
│   ├── package.json
│   └── .env (no incluido en el repositorio)
├── frontend/
│   ├── src/
│   ├── package.json
│   └── .env (no incluido en el repositorio)
└── README.md
```
---

## 🚀 Instalación y ejecución

### 1️⃣ Clonar el repositorio

---
```bash
git clone https://github.com/puricalvo/goApp.git
cd goApp
```
---

### 2️⃣ Backend

---
```bash
cd backend
fresh
```
---

El backend se ejecutará por defecto en el puerto configurado en el archivo `.env`.

### 3️⃣ Frontend

---
```bash
cd frontend
npm install
npm run dev
```
---

El frontend se ejecutará normalmente en:

---
```
http://localhost:5173
```
---

## 🔐 Variables de entorno

Este proyecto utiliza variables de entorno que **no están incluidas en el repositorio**.

Ejemplo de `.env` para el backend:

---
````env
PORT=3000
DB_HOST=localhost
DB_USER=root
DB_PASSWORD=password
DB_NAME=database
JWT_SECRET=secret
```
---
PORT=3000
DB_HOST=localhost
DB_USER=root
DB_PASSWORD=password
DB_NAME=database
JWT_SECRET=secret
---
````

Ejemplo de `.env` para el frontend:

```
---
VITE_API_URL=http://localhost:3000
---
```

---

## 📦 Build para producción (Frontend)

```
---
npm run build
---
```

Esto generará la carpeta `dist`, que **no se sube al repositorio**, ya que se genera automáticamente en producción.

---

## 👨‍💻 Autor

Proyecto desarrollado por **Puri Calvo** como parte del curso.

---

## 📄 Licencia

Este proyecto es solo para fines educativos.

```
---