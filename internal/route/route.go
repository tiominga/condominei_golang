package route

import (
	"condominei/internal/handler"
	"condominei/internal/repository"
	"condominei/internal/service"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, db *sql.DB) {
	// Monta as dependências do Auth, deixa cada strc disponível pra ser chamada dentro de seu respectivo pacote, já interligados 
	repAuth := repository.NewAuthRepository(db) //instancia o repositório e coloca o db nele (db que está no main.go e este arquivo é um "include" nele)
	svcAuth := service.NewAuthService(repAuth) //instancia o service e coloca a instância da linha acima no service, ligando repositorio e service
	hdlAuth := handler.NewAuthHandler(svcAuth) //instancia a handler e joga dentro dela a instância do service, ligando handler com service

	

	repCondominio := repository.NewCondominioRepository(db)
	svcCondominio := service.NewCondominioService(repCondominio)
	hdlCondominio := handler.NewCondominioHandler(svcCondominio)

	// Registra os grupos de rotas
	RegisterAuthRoutes(router, hdlAuth)
	RegisterHomeRoutes(router)
	RegisterDashboardRoutes(router)
	RegisterCondominioRoutes(router,hdlCondominio)


	
}
