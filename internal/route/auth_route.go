package route

import (
	"condominei/internal/handler"
	"condominei/internal/middleware"

	"github.com/gin-gonic/gin"
)
func RegisterAuthRoutes(router *gin.Engine, Authhandler *handler.AuthHandler) {
  
   router.GET("/usuarios", handler.Listar)
   router.GET("/login", handler.Login)

   auth := router.Group("/auth")
   auth.GET("/create", handler.Create)    
   auth.POST("/create", Authhandler.AddUser)
   auth.POST("/login", Authhandler.HandLogin)

   privated := router.Group("/")
   privated.Use(middleware.AuthRequired())  
   privated.GET("/auth/password-reset",handler.Reset)  

  
}
