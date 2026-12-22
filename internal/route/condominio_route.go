package route

import (
	"condominei/internal/handler"

	"github.com/gin-gonic/gin"
)


func RegisterCondominioRoutes(router *gin.Engine, hdl *handler.CondominioHandler){

	router.GET("/condominios/create",hdl.Create)
	router.POST("/condominios",hdl.Add)
	router.GET("/condominios",hdl.List)
	router.GET("/condominios/:id/editar",hdl.Edit)


}