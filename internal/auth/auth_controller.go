package auth

import "github.com/gin-gonic/gin"

func Listar(c *gin.Context) {

	c.HTML(200, "index.html", gin.H{
		"mensagem": c.Param("mensagem"),
	})

}

func Login(c *gin.Context){


	c.HTML(200,"auth/login.html",nil)

}

func Create(c *gin.Context){

	c.HTML(200,"auth/create.html",nil)

}

