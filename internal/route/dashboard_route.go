package route

import (
	"condominei/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterDashboardRoutes(router *gin.Engine){

	router.GET("/dashboar",handler.Dashboard)

}