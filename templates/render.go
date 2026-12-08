package templates

import (
	"github.com/gin-contrib/multitemplate"
)

func Setup() multitemplate.Renderer {
	r := multitemplate.NewRenderer()

	// 1. Telas isoladas (sem o menu lateral)
	r.AddFromFiles("home/index.html", "templates/home/index.html")
	r.AddFromFiles("auth/login.html", "templates/auth/login.html")
	r.AddFromFiles("auth/create.html", "templates/auth/create.html")
	r.AddFromFiles("auth/reset.html", "templates/auth/reset.html")

	// 2. Telas internas (herdam o templates/layouts/main.html)
	r.AddFromFiles("dashboard/index.html", "templates/layouts/main.html", "templates/dashboard/index.html")

	return r
}