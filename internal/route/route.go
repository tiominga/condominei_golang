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
	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	// Registra os grupos de rotas
	RegisterAuthRoutes(router, authHandler)
	RegisterHomeRoutes(router)
}
