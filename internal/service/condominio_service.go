package service

import (
	"condominei/internal/model"
	"condominei/internal/repository"
	"errors"
	"strings"
)

type CondominioService struct {
	repo *repository.CondominioRepository
}

func NewCondominioService(repo *repository.CondominioRepository) *CondominioService {
	return &CondominioService{repo: repo}
}

func (s *CondominioService) GetById(ID uint64) (* model.Condominio,error){

	
	c,err :=  s.repo.GetById(ID)

	if err != nil{

		return nil,errors.New("Id de condomínio inválido ou erro no servidor.")

	}

	return c,nil 

}

func (s *CondominioService) Insert(c *model.Condominio) error {
	
	if err := c.ValidarCondominio(); err != nil {
		return err
	}

	c.CNPJ = strings.TrimSpace(c.CNPJ)
	c.Email = strings.TrimSpace(c.Email)
	c.CEP = strings.TrimSpace(c.CEP)

	// Só verifica duplicidade quando o campo foi informado.
	if c.CNPJ != "" {
		existe, err := s.repo.JaTem("cnpj", c.CNPJ)
		if err != nil {
			return errors.New("erro ao verificar CNPJ")
		}
		if existe > 0 {
			return errors.New("este CNPJ já está cadastrado")
		}
	}

	if c.Email != "" {
		existe, err := s.repo.JaTem("email", c.Email)
		if err != nil {
			return errors.New("erro ao verificar e-mail")
		}
		if existe > 0 {
			return errors.New("este e-mail já está cadastrado")
		}
	}

	if c.Status == 0 {
		c.Status = 1
	}

	return s.repo.Create(c)
}

// DataTableResponse é o formato padrão que o DataTables consome com ajax.
type DataTableResponse struct {
	Data []model.Condominio `json:"data"`
}

// ListGrid busca todos os condomínios e devolve no formato pronto para o DataTables.
func (s *CondominioService) ListGrid() (DataTableResponse, error) {
	items, err := s.repo.List()
	if err != nil {
		return DataTableResponse{}, err
	}

	// Evita serializar "data": null quando a tabela estiver vazia (o DataTables exige []).
	if items == nil {
		items = []model.Condominio{}
	}

	return DataTableResponse{
		Data: items,
	}, nil
}