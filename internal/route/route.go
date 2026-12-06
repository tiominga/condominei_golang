package route

import (
	"condominei/internal/handler"
	"condominei/internal/repository"
	"condominei/internal/service"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, db *sql.DB) {
	// Monta as dependências do Auth
	authRepo := repository.NewAuthRepository(db) //entrega o banco para o repositório
	authService := service.NewAuthService(authRepo) //entrega o reposítório para a service
	authHandler := handler.NewAuthHandler(authService) //entrega a service para a handler

	// Registra os grupos de rotas
	RegisterAuthRoutes(router, authHandler)
	RegisterHomeRoutes(router)
}
