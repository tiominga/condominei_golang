package auth

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *AuthHandler) {
	router.GET("/usuarios", Listar)
	router.GET("/login", Login)
	router.GET("/auth/create", Create)

	router.POST("/auth/create", handler.AddUser)
	router.POST("/auth/login", handler.HandLogin)
}