package main

import (
	"github.com/gin-gonic/gin"
	"go-crud-api/internal/routes"
)

func main() {
	r := gin.Default() // router + logger + recovery

	routes.RegisterRoutes(r)

	r.Run(":8080") // start server
}
