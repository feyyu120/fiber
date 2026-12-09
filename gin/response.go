package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Ok(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"message": msg})
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.GET("/get", func(c *gin.Context) {
		Ok(c, http.StatusOK, "succefully got")
	})

	r.Run(":3000")
}
