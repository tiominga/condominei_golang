package model

import "testing"

func TestCondominio(t *testing.T) {
    c := Condominio{
        Nome:  "Condomínio Teste",
        Email: "teste@email.com",
        CNPJ:  "12345678000199",
        CEP:   "88790000",
    }

    if err := c.validarCondominio(); err != nil {
        t.Errorf("Erro inesperado: %v", err)
    }
}

func TestUsuario(t *testing.T) {
    // Testes da model Usuario
}