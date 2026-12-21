package handler

import (
	"github.com/gin-gonic/gin"
)

func Dashboard(c *gin.Context) {
	c.HTML(200, "dashboard/index.html", gin.H{
		"MenuAtivo": "dashboard",
	})
}

func DashboardTable(c *gin.Context){

	c.HTML(200, "dashboard/index_table.html", gin.H{

		"MenuAtivo": "dashboard",

	})

}

