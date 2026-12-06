package middleware

import (
	"fmt"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)




func Logado(c *gin.Context) uint64{

   session := sessions.Default(c)
   userID := session.Get("user_id")	

   fmt.Printf("DEBUG SESSAO -> valor: %v | tipo: %T\n", userID, userID)

   if id, ok := userID.(uint64); ok{ //se userID for mesmo uint ok é true e id recebe o valor, se ok é true retrn id 

		return id

   }

   return 0

} 