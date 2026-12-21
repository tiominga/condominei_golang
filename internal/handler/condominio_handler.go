package handler

import (
	"condominei/internal/model"
	"condominei/internal/service"

	"github.com/gin-gonic/gin"
)


type CondominioHandler struct {

	service *service.CondominioService

}

func NewCondominioHandler(svc *service.CondominioService) *CondominioHandler {

	return &CondominioHandler{

		service: svc,

	}

}


func (h *CondominioHandler) Create(c *gin.Context){

	c.HTML(200, "condominio/create.html", nil)

}

func (h *CondominioHandler) Add(c *gin.Context){

	stc_condominio := &model.Condominio{

		Nome : c.PostForm("nome"),
		RazaoSocial: c.PostForm("razao_social"),
		CNPJ: c.PostForm("cnpj"),
		Email: c.PostForm("email"),
		Telefone: c.PostForm("telefone"),
		CEP: c.PostForm("cep"),
		Endereco: c.PostForm("endereco"),
		Numero: c.PostForm("numero"),
		Complemento: c.PostForm("complemento"),
		Bairro: c.PostForm("bairro"),
		Cidade: c.PostForm("cidade"),
		Estado: c.PostForm("estado"),
		Observacoes: c.PostForm("observacoes"),
		

	}

	err := h.service.Insert(stc_condominio)

	if err != nil {

		c.HTML(400,"condominio/create.html",gin.H{

			"Mensagem": err.Error(),
			"Condominio": stc_condominio,

		})

		return

	}

	c.HTML(200,"condominio/create.html",gin.H{

		"Mensagem": "Condomínio salvo com sucesso",

	})

	return

	

}

