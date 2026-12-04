package auth

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine,repo *AuthRepository){

	router.GET("/usuarios",Listar)
	router.GET("/login",Login)
	router.GET("/auth/create",Create)
	router.POST("/auth/create", func(c *gin.Context) {AddUser(c, repo)})
	router.POST("/auth/login",func(c *gin.Context) {HandLogin(c,repo)})
	
	
}
