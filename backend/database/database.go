package database

//go get gorm.io/driver/mysql
//go get gorm.io/gorm
/*import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

)

var Database = func() (db *gorm.DB) {
	//se valida existencia .env y variables de entorno
	errorVariables := godotenv.Load()
	if errorVariables != nil {
		fmt.Println("Error cargando archivo .env")
		panic(errorVariables)

	}
	//dsn := "root123456@tcp(localhost:3306)/golang1?charset=utf8mb4&parseTime=True&loc=Local"
	dsn := os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@tcp(" + os.Getenv("DB_SERVER") + ":" + os.Getenv("DB_PORT") + ")/" + os.Getenv("DB_NAME") + "?charset=utf8mb4&parseTime=True&loc=Local"
	if db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{}); err != nil {
		fmt.Println("Error de conexión")
		panic(err)
	} else {
		fmt.Println("Conexión exitosa")
		return db
	}
}() */

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var Database *gorm.DB

func Connect() (*gorm.DB, error) {
	if err := godotenv.Load(); err != nil {
		log.Println(".env no encontrado; usando variables de entorno:", err)
	}
	dsn := os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@tcp(" + os.Getenv("DB_SERVER") + ":" + os.Getenv("DB_PORT") + ")/" + os.Getenv("DB_NAME") + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("Error de conexión")
		return nil, err
	}
	Database = db
	fmt.Println("Conexión exitosa a mysql")
	return db, nil
}

// Close cierra la conexión subyacente de la base de datos si está abierta
func Close() error {
	if Database == nil {
		return nil
	}
	sqlDB, err := Database.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
