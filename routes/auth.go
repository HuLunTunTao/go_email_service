package routes

import (
	"go-email-service/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.Engine){
	r.POST("login",func(c *gin.Context){
		var req struct{
			Password string `json:"password"`
		}
		if err:=c.ShouldBindJSON(&req);err!=nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
			return
		}
		if req.Password!=utils.AppConfig.JWT.Secret{
			c.JSON(http.StatusUnauthorized,gin.H{"error":"invalid password"})
			return
		}
		token,err:=utils.GenerateJWT()
		if err!=nil{
			c.JSON(http.StatusInternalServerError,gin.H{"error":err.Error()})
			return
		}
		c.JSON(http.StatusOK,gin.H{"token":token})
	})
}