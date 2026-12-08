package service

import (
	"condominei/internal/model"
	"condominei/internal/repository"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.AuthRepository
}

func NewAuthService(repo *repository.AuthRepository) *AuthService {
	return &AuthService{repo: repo}
}


func (s *AuthService) Insert(a *model.Auth) error {
	// Gera o hash da senha antes de mandar para o repository salvar no banco
	hash, err := bcrypt.GenerateFromPassword([]byte(a.Senha), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	a.Senha = string(hash)

	return s.repo.Create(a)
}

//EmailExists retorna 1 caso o email exista e 0 caso não exista.
func (s *AuthService) EmailExists(a *model.Auth) (int,error) {
	
	tem_email,err := s.repo.EmailExists(a) 

	if err != nil{

		return 1,err

	}

	return tem_email,nil

}


func (s *AuthService) ServLogin(a *model.Auth) error {
	if err := s.repo.FindByEmail(a); err != nil {
		return errors.New("Email ou senha não conferem.")
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(a.SenhaBanco),
		[]byte(a.Senha),
	)
	if err != nil {
		return errors.New("Email ou senha não conferem.")
	}

	return nil
}
