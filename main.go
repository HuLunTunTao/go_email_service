package main

import (
	"fmt"
	"go-email-service/routes"
	"go-email-service/tasks"
	"go-email-service/utils"

	"github.com/gin-gonic/gin"
)

func main() {
    utils.LoadTemplates()
	utils.LoadConfig()
	utils.InitJWT()
    tasks.StartEmailWorker()

    r := gin.Default()
    routes.RegisterRoutes(r)

	port:=utils.AppConfig.NET.Port

    r.Run(":" + fmt.Sprint(port))
}