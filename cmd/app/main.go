package main

import (
	"condominei/internal/database"
	"condominei/internal/middleware"
	"condominei/internal/route"
	"condominei/internal/session"
	"condominei/internal/template"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db := database.MustConnect()
	defer db.Close()

	router := gin.Default()	
	router.HTMLRender = template.Setup()
	router.Static("/static", "./static")
	
	session.Setup(router) // Primeiro configura as sessões e o csrf, antes de registrar as rotas
	router.Use(middleware.CSRF())
	
	route.RegisterRoutes(router, db)	

	router.Run(":8000")

}




