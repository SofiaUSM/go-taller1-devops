// main.go
package main

import (
	"fmt"
	"log"
	"student-api/pkg"

	"github.com/caarlos0/env/v11"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Config struct {
	Port       string `env:"APP_PORT" envDefault:"8080"`
	DBHost     string `env:"DB_HOST" envDefault:"localhost:3306"`
	DBName     string `env:"DB_NAME" envDefault:"students"`
	DBUser     string `env:"DB_USER" envDefault:"root"`
	DBPassword string `env:"DB_PASSWORD" envDefault:"123456"`
}

func main() {
	// Conexión a la base de datos

	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("%+v", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error de conexión a la base de datos:", err)
	}

	// Migrar el esquema
	pkg.Migrate(db)

	// Configurar el router
	router := gin.Default()
	pkg.SetupRoutes(router, db)

	// Iniciar el servidor
	if err := router.Run(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatal("Error al iniciar el servidor:", err)
	}
}
