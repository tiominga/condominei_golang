package auth

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

type Auth struct {
    ID        uint64
    Email     string
    Senha     string
    Status    int
    CreatedAt time.Time
    UpdatedAt time.Time
}

func (a Auth) Validar() error {
	if strings.TrimSpace(a.Email) == "" {
		return errors.New("o e-mail é obrigatório")
	}

	if _, err := mail.ParseAddress(a.Email); err != nil {
		return errors.New("o e-mail informado é inválido")
	}

	if strings.TrimSpace(a.Senha) == "" {
		return errors.New("a senha é obrigatória")
	}

	if len(a.Senha) < 8 {
		return errors.New("a senha deve ter pelo menos 8 caracteres")
	}

	if a.Status != 0 && a.Status != 1 {
		return errors.New("status inválido")
	}

	return nil
}



