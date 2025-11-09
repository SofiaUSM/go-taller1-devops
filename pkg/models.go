// models.go
package pkg

import (
	"gorm.io/gorm"
)

// Student representa la estructura de un estudiante
type Student struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// Migrate realiza la migración del esquema
func Migrate(db *gorm.DB) {
	db.AutoMigrate(&Student{})
}
