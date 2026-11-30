package auth

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine){

	router.GET("/usuarios",Listar)
	router.GET("/login",Login)
	router.GET("/auth/create",Create)
	router.POST("/auth/create",AddUser)
	
	
}
