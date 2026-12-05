package main

import (
	"condominei/internal/database"
	"condominei/internal/route"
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

	// Centraliza todas as rotas (inclusive Auth e Home) dentro de internal/routes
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
