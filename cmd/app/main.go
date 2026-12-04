package main

import (
	"condominei/internal/auth"
	"condominei/internal/database"
	"condominei/internal/home"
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

	// Monta as dependências do Auth
	authRepo := auth.NewAuthRepository(db)
	authService := auth.NewAuthService(authRepo)
	authHandler := auth.NewAuthHandler(authService)

	// Registra as rotas
	auth.RegisterRoutes(router, authHandler)

	home.RegisterRoutes(router)

	router.Run(":8000")
}

func Conn() *sql.DB {
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	return db
}