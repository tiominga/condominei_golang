package route

import (
	"condominei/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(router *gin.Engine, Authhandler *handler.AuthHandler) {	
	
	router.GET("/usuarios", handler.Listar)
	router.GET("/login", handler.Login)
	router.GET("/auth/create", handler.Create)
	router.GET("/auth/password-reset",handler.Reset)
	
	router.POST("/auth/create", Authhandler.AddUser)
	router.POST("/auth/login", Authhandler.HandLogin)
	
}