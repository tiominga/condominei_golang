package main

import (
	"condominei/internal/auth"
	"condominei/internal/home"

	"github.com/gin-gonic/gin"
)

func main(){


	router := gin.Default()

	router.LoadHTMLGlob("templates/**/*.html")

	router.Static("/static", "./static")

	home.RegisterRoutes(router)
	auth.RegisterRoutes(router)

	router.Run(":8000")

}