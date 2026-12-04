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

	
	
	router := gin.Default()

	router.LoadHTMLGlob("templates/**/*.html")

	router.Static("/static", "./static")

	authRepo := auth.NewAuthRepository(db)  
	auth.RegisterRoutes(router,authRepo) //envie o db para a rota

	home.RegisterRoutes(router)
	

	router.Run(":8000")

}

func Conn() *sql.DB {
	
	db, err := database.Connect() //chama de internal/database/connection usando o .env
	if err != nil {
		log.Fatal(err)
	}
	return db
}

