package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID     int     `json:"id"`
	Title  string  `json:"title" binding:"required,min=3"`
	Author string  `json:"author" binding:"required"`
	Price  float64 `json:"price" binding:"required,gt=0"`
}

func BookMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		xip := c.GetHeader("X-API-Key")
		if xip != "secret123" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}
		c.Next()
	}
}

func main() {

	gin.SetMode(gin.ReleaseMode)

	//slice of books
	books := []Book{
		{ID: 1, Title: "Atomic Habits", Author: "James Clear", Price: 20.0},
		{ID: 2, Title: "Deep Work", Author: "Cal Newport", Price: 18.5},
		{ID: 3, Title: "The Pragmatic Programmer", Author: "Andrew Hunt & David Thomas", Price: 35.0},
		{ID: 4, Title: "Clean Code", Author: "Robert C. Martin", Price: 32.0},
		{ID: 5, Title: "The Psychology of Money", Author: "Morgan Housel", Price: 16.0},
		{ID: 6, Title: "Zero to One", Author: "Peter Thiel", Price: 19.0},
	}
	app := gin.Default()
	api := app.Group("api/v1")

	{
		api.GET("/books", func(c *gin.Context) {
			author := c.Query("author")
			for _, book := range books {
				if author == book.Author {
					c.JSON(http.StatusOK, gin.H{
						"book": book,
					})
					return
				}

			}
			c.JSON(http.StatusOK, books)
		})

		api.GET("/books/:id", func(c *gin.Context) {
			strid := c.Param("id")
			id, err := strconv.Atoi(strid)
			if err != nil {
				log.Println("Invalid number:", err)
				return
			}

			for _, book := range books {
				if id == book.ID {
					c.JSON(http.StatusOK, book)
					return
				}

			}
			c.JSON(http.StatusNotFound, "not found")

		})

		api.POST("/books", BookMiddleware(), func(c *gin.Context) {
			var book Book
			if err := c.ShouldBind(&book); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "invalide input",
				})
				return
			}
			c.JSON(http.StatusCreated, "succefully created")
			books = append(books, book)
		})

		api.GET("/old", func(c *gin.Context) {
			c.Redirect(http.StatusMovedPermanently, "https://www.google.com/")
		})
	}
	log.Print("app is running")
	app.Run()
}
