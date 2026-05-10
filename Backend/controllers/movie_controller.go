package controllers

import (
	"gomongo/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateMovie creates a new movie record
func CreateMovie(c *gin.Context) {
	var movie models.Movie

	// Bind JSON request body to Movie struct
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Insert movie into database
	err := models.InsertMovie(movie)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create movie", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Movie created successfully",
		"movie":   movie,
	})
}

// GetAllMovies retrieves all movies from the database
func GetAllMovies(c *gin.Context) {
	movies := models.ListAll("")

	if movies == nil {
		c.JSON(http.StatusOK, gin.H{"movies": []models.Movie{}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":  len(movies),
		"movies": movies,
	})
}

// GetMovie retrieves a single movie by ID
func GetMovie(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
		return
	}

	movie := models.Find("")
	if (models.Movie{}) == movie {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"movie": movie})
}

// UpdateMovie updates an existing movie record
func UpdateMovie(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
		return
	}

	var movie models.Movie

	// Bind JSON request body to Movie struct
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Update movie in database
	err := models.UpdateMovie(id, movie)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update movie", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Movie updated successfully",
		"id":      id,
		"movie":   movie,
	})
}

// DeleteMovie deletes a movie record by ID
func DeleteMovie(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
		return
	}

	// Delete movie from database
	err := models.DeleteMovie(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete movie", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Movie deleted successfully",
		"id":      id,
	})
}
