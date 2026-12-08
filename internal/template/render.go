package template

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/multitemplate"
)

func Setup() multitemplate.Renderer {
	r := multitemplate.NewRenderer()
	baseLayout := "templates/layouts/main.html"

	err := filepath.WalkDir("templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Ignora diretórios, arquivos que não são .html e a própria pasta de layouts
		if d.IsDir() || filepath.Ext(path) != ".html" || strings.HasPrefix(path, "templates/layouts") {
			return nil
		}

		// Transforma "templates/auth/login.html" em "auth/login.html"
		relPath, err := filepath.Rel("templates", path)
		if err != nil {
			return err
		}
		nomeTemplate := filepath.ToSlash(relPath)

		// Páginas públicas/isoladas (sem menu lateral)
		if strings.HasPrefix(nomeTemplate, "home/") || strings.HasPrefix(nomeTemplate, "auth/") {
			r.AddFromFiles(nomeTemplate, path)
			return nil
		}

		// Todas as outras páginas internas herdam automaticamente o layouts/main.html
		r.AddFromFiles(nomeTemplate, baseLayout, path)
		return nil
	})

	if err != nil {
		panic("Erro ao carregar templates: " + err.Error())
	}

	return r
}