// routes.go
package pkg

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	router.GET("/students", func(c *gin.Context) {
		var students []Student
		db.Find(&students)
		c.JSON(http.StatusOK, students)
	})

	router.GET("/students/:id", func(c *gin.Context) {
		var student Student
		id := c.Param("id")
		if result := db.First(&student, id); result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
			return
		}
		c.JSON(http.StatusOK, student)
	})

	router.POST("/students", func(c *gin.Context) {
		var student Student
		if err := c.ShouldBindJSON(&student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		db.Create(&student)
		c.JSON(http.StatusCreated, student)
	})

	router.DELETE("/students/:id", func(c *gin.Context) {
		id := c.Param("id")
		if result := db.Delete(&Student{}, id); result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
