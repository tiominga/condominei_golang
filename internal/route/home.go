package route

import (
	"condominei/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterHomeRoutes(router *gin.Engine){
	
	router.GET("/",handler.Home)
	
}
