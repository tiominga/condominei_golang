package route

import (
	"condominei/internal/handler"
	"condominei/internal/middleware"

	"github.com/gin-gonic/gin"
)
func RegisterAuthRoutes(router *gin.Engine, hdl *handler.AuthHandler) {
  
   router.GET("/usuarios", hdl.Listar)
   router.GET("/login", hdl.Login)

   auth := router.Group("/auth")
   auth.GET("/create", hdl.Create)    
   auth.POST("/create", hdl.AddUser) //
   auth.POST("/login", hdl.HandLogin)

   privated := router.Group("/")
   privated.Use(middleware.AuthRequired())  
   privated.GET("/auth/password-reset",hdl.Reset)  

  
}