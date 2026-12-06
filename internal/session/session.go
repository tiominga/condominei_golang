package session

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/sessions"        //pacote session
	"github.com/gin-contrib/sessions/cookie" //pacote cookie
)

func Setup(router *gin.Engine) {

    key1 := os.Getenv("session_key1")
    key2 := os.Getenv("session_key2")

    store := cookie.NewStore(
        []byte(key1),
        []byte(key2),
    )

    store.Options(sessions.Options{
        Path:     "/",
        MaxAge:   60 * 60 * 8, //8 horas
        HttpOnly: true,
        Secure:   false,
        SameSite: http.SameSiteLaxMode,
    })

    router.Use(sessions.Sessions("condominei", store))
}
