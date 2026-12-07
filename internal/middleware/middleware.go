package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

//authentication
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		if id, ok := session.Get("user_id").(uint64); ok && id > 0 {
			c.Set("user_id", id)
			c.Next()
			return
		}
		c.Redirect(http.StatusFound, "/login")
		c.Abort()
	}
}

func GetUserID(c *gin.Context) uint64 {
	return c.GetUint64("user_id")
}

//csrf
func CSRF() gin.HandlerFunc {
    protection := http.NewCrossOriginProtection()

    return func(c *gin.Context) {
        if err := protection.Check(c.Request); err != nil {
            c.AbortWithStatus(http.StatusForbidden)
            return
        }

        c.Next()
    }
}
