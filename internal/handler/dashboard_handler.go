package handler

import (
	"github.com/gin-gonic/gin"
)

func Dashboard(c *gin.Context) {
	c.HTML(200, "dashboard/index.html", gin.H{
		"MenuAtivo": "dashboard",
	})
}

