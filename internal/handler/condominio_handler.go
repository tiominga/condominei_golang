package handler

import (
	"condominei/internal/model"
	"condominei/internal/service"
	"net/http"
	"strconv"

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

func (h *CondominioHandler) Create(c *gin.Context) {
	c.HTML(http.StatusOK, "condominio/create.html", nil)
}

func (h *CondominioHandler) Add(c *gin.Context) {
	stcCondominio := &model.Condominio{
		Nome:        c.PostForm("nome"),
		RazaoSocial: c.PostForm("razao_social"),
		CNPJ:        c.PostForm("cnpj"),
		Email:       c.PostForm("email"),
		Telefone:    c.PostForm("telefone"),
		CEP:         c.PostForm("cep"),
		Endereco:    c.PostForm("endereco"),
		Numero:      c.PostForm("numero"),
		Complemento: c.PostForm("complemento"),
		Bairro:      c.PostForm("bairro"),
		Cidade:      c.PostForm("cidade"),
		Estado:      c.PostForm("estado"),
		Observacoes: c.PostForm("observacoes"),
	}

	if err := h.service.Insert(stcCondominio); err != nil {
		c.HTML(http.StatusBadRequest, "condominio/create.html", gin.H{
			"Erro":       err.Error(),
			"Condominio": stcCondominio,
		})
		return
	}

	c.HTML(http.StatusOK, "condominio/create.html", gin.H{
		"Mensagem": "Condomínio salvo com sucesso",
	})
}

func (h *CondominioHandler) List(c *gin.Context) {
	grid, err := h.service.ListGrid()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "condominio/list.html", gin.H{
			"Erro": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "condominio/list.html", gin.H{
		"Condominios": grid.Data,
	})
}

func (h *CondominioHandler) ListGrid(c *gin.Context) {
	grid, err := h.service.ListGrid()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, grid)
}


func (h *CondominioHandler) Edit(c *gin.Context){

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.HTML(http.StatusBadRequest, "condominio/list.html", gin.H{"Erro": "ID inválido"})
		return
	}
	m, err := h.service.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "condominio/list.html", gin.H{"Erro": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "condominio/edit.html", gin.H{"Condominio": m})

	
}