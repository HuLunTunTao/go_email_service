package routes

import (
	"go-email-service/tasks"
	"go-email-service/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterEmailRoutes(r *gin.Engine){
	r.POST("send_verfication",func(c *gin.Context){
		token:=c.GetHeader("Authorization")
		if !utils.VerifyJWT(token){
			c.JSON(http.StatusUnauthorized,gin.H{"error":"invalid token"})
			return
		}

		var req struct{
			To string `json:"to"`
			Code string `json:"code"`
		}

		if err:=c.ShouldBindJSON(&req);err!=nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
			return
		}

		tasks.EnqueueEmail(req.To,req.Code)
		c.JSON(http.StatusOK,gin.H{"status":"queued"})
	})
}