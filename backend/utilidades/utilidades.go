package utilidades

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
	gomail "gopkg.in/gomail.v2"
)

func EnviarCorreo(correo string, asunto string, cuerpo string) error {
	// Cargar variables de entorno desde el archivo .env
	err := godotenv.Load()
	if err != nil {
		return err
	}
	// enviamos el email
	msg := gomail.NewMessage()
	msg.SetHeader("From", "test@tusitio.com")
	msg.SetHeader("To", correo)
	msg.SetHeader("Subject", asunto)
	msg.SetBody("text/html", cuerpo)
	// Configurar la conexión con el servicio SMTP
	n := gomail.NewDialer(
		os.Getenv("SMTP_SERVER"),
		func() int {
			port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
			return port
		}(),
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASSWORD"),
	)
	if err := n.DialAndSend(msg); err != nil {
		return err
	}
	return nil

}
