package main

import (
	"gomongo/controllers"
	"gomongo/models"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Connect to database
	err := models.ConnectDatabse()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// Movies CRUD routes
	movies := r.Group("/movies")
	{
		movies.POST("/", controllers.CreateMovie)      // Create
		movies.GET("/", controllers.GetAllMovies)      // Read All
		movies.GET("/:id", controllers.GetMovie)       // Read One
		movies.PUT("/:id", controllers.UpdateMovie)    // Update
		movies.DELETE("/:id", controllers.DeleteMovie) // Delete
	}

	log.Println("Server started on port 8080")
	r.Run() // default port 8080
}
