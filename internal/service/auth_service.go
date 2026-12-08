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

	if err := a.ValidarAuth(); err != nil {
		return err
	}

	EmailJaExiste,err := s.repo.EmailExists(a)

	if err != nil{
		return errors.New("Erro ao verificar e-mail")		
	}

	if EmailJaExiste == 1{

		return errors.New("Este email já existe")

	}

	// Gera o hash da senha antes de mandar para o repository salvar no banco
	hash, err := bcrypt.GenerateFromPassword([]byte(a.Senha), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	a.Senha = string(hash)

	return s.repo.Create(a)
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
