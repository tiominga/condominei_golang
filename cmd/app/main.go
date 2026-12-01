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

func main(){

	db := Conn()
	defer db.Close()	

	authRepo := auth.NewAuthRepository(db)  //envie o db para a rota
	
	router := gin.Default()

	router.LoadHTMLGlob("templates/**/*.html")

	router.Static("/static", "./static")

	home.RegisterRoutes(router)
	auth.RegisterRoutes(router,authRepo)

	router.Run(":8000")

}

func Conn() *sql.DB {
	
	db, err := database.Connect() //chama de internal/database/connection usando o .env
	if err != nil {
		log.Fatal(err)
	}
	return db
}
