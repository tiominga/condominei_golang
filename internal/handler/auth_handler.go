package handler

import (
	"condominei/internal/middleware"
	"condominei/internal/model"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/sessions"
)

type AuthHandler struct {
	service AuthUseCase
}

type AuthUseCase interface {
	Insert(a *model.Auth) error
	ServLogin(a *model.Auth) error
}

func NewAuthHandler(service AuthUseCase) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func Listar(c *gin.Context) {
	c.HTML(200, "index.html", gin.H{
		"mensagem": c.Param("mensagem"),
	})
}

func Login(c *gin.Context) {
	c.HTML(200, "auth/login.html", nil)
}

func Reset(c *gin.Context){

	if middleware.Logado(c) != 0{
	c.HTML(200,"auth/reset.html",nil)
	}

}

func Create(c *gin.Context) {
	c.HTML(200, "auth/create.html", nil)
}

func (h *AuthHandler) AddUser(c *gin.Context) {
	stc_auth := &model.Auth{
		Nome:  c.PostForm("nome"),
		Email: c.PostForm("email"),
		Senha: c.PostForm("senha"),
	}

	if stc_auth.Senha != c.PostForm("confirmar_senha") {
		c.HTML(400, "auth/create.html", gin.H{
			"Mensagem": "As senhas não coincidem.",
		})
		return
	}

	err := h.service.Insert(stc_auth)

	if err != nil {
		c.HTML(400, "auth/create.html", gin.H{
			"Mensagem": err.Error(),
		})
		return
	}

	c.HTML(200, "auth/create.html", gin.H{
		"Mensagem": "Cadastro realizado com sucesso",
	})
}

func (h *AuthHandler) HandLogin(c *gin.Context) {
	stc_auth := &model.Auth{ //aponta para a stc a e coloca nela email e senha
		Email: c.PostForm("email"),
		Senha: c.PostForm("senha"),
	}

	err := h.service.ServLogin(stc_auth) //passa para a função que procura pelo email e senha

	if err != nil {
		c.HTML(400, "auth/login.html", gin.H{
			"Mensagem": "Email ou senha inválidos.",
		})
		return
	}

	session := sessions.Default(c)

	session.Set("user_id",stc_auth.ID)

	err_session := session.Save()
	if err_session  != nil{

		fmt.Println("Erro ao criar a sessao %v",err_session)

	}

	mensagem := fmt.Sprintf("login encontrado. Seu id é: %v",session.Get("user_id"))

	c.HTML(200, "auth/login.html", gin.H{
		"Mensagem": mensagem,
	})
}