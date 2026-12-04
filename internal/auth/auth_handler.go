package auth

import (
	"github.com/gin-gonic/gin"
)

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


func AddUser(c *gin.Context, repo *AuthRepository) {

	stc_auth := &Auth{

		Nome: c.PostForm("nome"),
		Email: c.PostForm("email"),
		Senha: c.PostForm("senha"),	

	}

	

	if stc_auth.Senha != c.PostForm("confirmar_senha"){

		c.HTML(400, "auth/create.html",gin.H{

			"Mensagem":"As senhas não coincidem.",

		})
		return

	}

	err := Insert(repo, stc_auth)

	if err != nil{

		c.HTML(400,"auth/create.html",gin.H{

			"Mensagem":err.Error(),

		})
		return


	}


	c.HTML(200, "auth/create.html", gin.H{

		"Mensagem": "Cadastro realizado com sucesso",

	})
}


func HandLogin (c *gin.Context,repo *AuthRepository){

	stc_auth := &Auth{

		Email: c.PostForm("email"),
		Senha: c.PostForm("senha"),
	}

	err := ServLogin(repo,stc_auth)

	if err != nil{

		c.HTML(400,"auth/login.html",gin.H{

			"Mensagem": "Email ou senha inválidos.",

		})

		return

	}

	c.HTML(200,"/auth/login.html",gin.H{

		"Mensagem":"Login encontrado",

	})

}


