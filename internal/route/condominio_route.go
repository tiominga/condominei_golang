package route

import (
	"condominei/internal/handler"

	"github.com/gin-gonic/gin"
)


func RegisterCondominioRoutes(router *gin.Engine, hdl *handler.CondominioHandler){

	router.GET("/condominios",hdl.Create)
	router.POST("/condominio/create",hdl.Add)


}