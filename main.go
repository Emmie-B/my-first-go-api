package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	albums := gin.Default()
	albums.GET("/albums", getAlbums)
	albums.POST("/albums", addAlbum)
	albums.GET("/albums/:id", getAlbumByID)
	albums.PUT("/albums/:id", updateAlbumByID)

	albums.Run("localhost:8080")
}

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

// getAlbums responds with the list of all albums as JSON.
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// addAlbum adds an album from JSON received in the request body.
func addAlbum(c *gin.Context) {

	var newAlbum album

	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, albums)

}

// get album by ID
func getAlbumByID(c *gin.Context){
	id := c.Param("id")

	for _, a := range albums{
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}



// update album by ID
func updateAlbumByID(c *gin.Context){
	id := c.Param("id")

	for i, a := range albums{
		if a.ID == id {
			var updatedAlbum album
			if err := c.BindJSON(&updatedAlbum); err != nil {
				return
			}
			albums[i] = updatedAlbum
			c.IndentedJSON(http.StatusOK, updatedAlbum)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}