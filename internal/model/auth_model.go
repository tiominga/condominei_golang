package model

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

type Auth struct {
    ID        uint64	`json:"id"`
	Nome 	  string	`json:"nome"`	
    Email     string	`json:"email"`
    Senha     string	`json:"-"`
	SenhaBanco string	`json:"-"`
    Status    int		`json:"status"`
	CreatedAt time.Time	`json:"created_at"`
    UpdatedAt time.Time	`json:"updated_at"`
}

func (a Auth) ValidarAuth() error {
	
	if strings.TrimSpace(a.Email) == "" {
		return errors.New("o e-mail é obrigatório")
	}
	
	if _, err := mail.ParseAddress(a.Email); err != nil {
		return errors.New("O e-mail informado é inválido.")
	}

	if strings.TrimSpace(a.Senha) == "" {
		return errors.New("A senha é obrigatória.")
	}

	if strings.TrimSpace(a.Nome) == ""{
		return errors.New("O nome é obrigatório.")

	}

	if len(a.Senha) < 8 {
		return errors.New("A senha deve ter pelo menos 8 caracteres.")
	}

	if a.Status != 0 && a.Status != 1 {
		return errors.New("status inválido")
	}

	return nil
}



