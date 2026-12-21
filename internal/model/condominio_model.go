package model

import (
	"condominei/internal/validation"
	"errors"
	"net/mail"
	"strings"
	"time"
)


type Condominio struct{

    ID           uint64    `json:"id"`
    Nome         string    `json:"nome"`
    RazaoSocial  string    `json:"razao_social"`
    CNPJ         string    `json:"cnpj"`
    Email        string    `json:"email"`
    Telefone     string    `json:"telefone"`
    CEP          string    `json:"cep"`
    Endereco     string    `json:"endereco"`
    Numero       string    `json:"numero"`
    Complemento  string    `json:"complemento"`
    Bairro       string    `json:"bairro"`
    Cidade       string    `json:"cidade"`
    Estado       string    `json:"estado"`
    Observacoes  string    `json:"observacoes"`
    Status       int8      `json:"status"`
    CriadoEm     time.Time `json:"criado_em"`
    AtualizadoEm time.Time `json:"atualizado_em"`
}

func (c *Condominio) ValidarCondominio() error{

	c.CNPJ = validation.NumbersJust(c.CNPJ) 

	c.CEP = validation.NumbersJust(c.CEP)

	if strings.TrimSpace(c.Nome) == ""{

		return errors.New("O nome do condomínio é obrigatório")

	}

	if strings.TrimSpace(c.Email) != ""{

		if _, err := mail.ParseAddress(c.Email); err != nil {
			return errors.New("O e-mail informado é inválido.")
		}
	}
	
	if strings.TrimSpace(c.CNPJ) != "" && len(strings.TrimSpace(c.CNPJ)) != 14{

		return errors.New("O CNPJ precisa ter 14 dígitos")

	}

	if validation.IsValidCNPJ(c.CNPJ) == false{

		return errors.New("O CNPJ é inválido.")

	}

	if strings.TrimSpace(c.CEP) != "" && len(strings.TrimSpace(c.CEP)) != 8{

		return errors.New("O CEP precisa ter 8 dígitos")

	}

	return nil

}
	



