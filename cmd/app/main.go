package main

import (
	"condominei/internal/database"
	"condominei/internal/middleware"
	"condominei/internal/route"
	"condominei/internal/session"
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db := Conn()
	defer db.Close()

	router := gin.Default()
	router.LoadHTMLGlob("templates/**/*.html")
	router.Static("/static", "./static")

	// Primeiro configura as sessões e o csrf, antes de registrar as rotas
	session.Setup(router)
	router.Use(middleware.CSRF())
	
	route.RegisterRoutes(router, db)	

	
	

	

	router.Run(":8000")

	
}

func Conn() *sql.DB {
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	return db
}


