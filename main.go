package main

import (
	"go-email-service/routes"
	"go-email-service/tasks"
	"go-email-service/utils"

	"github.com/gin-gonic/gin"
)

func main() {
    utils.LoadTemplates()
    tasks.StartEmailWorker()

    r := gin.Default()
    routes.RegisterRoutes(r)
    r.Run(":8080")
}