package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func healthCheck(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, "health ok")
}

func main() {
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	router := gin.Default()
	router.GET("/health-check", healthCheck)

	router.Run(fmt.Sprintf("%s:%s", host, port))
}
