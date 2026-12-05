package service

import (
	"condominei/internal/model"
	"condominei/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.AuthRepository
}

func NewAuthService(repo *repository.AuthRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

func Valido(a *model.Auth) error {
	return a.ValidarAuth()
}

func CriptografaSenha(a *model.Auth) error {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(a.Senha),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	a.Senha = string(hash)
	return nil
}

func (s *AuthService) Insert(a *model.Auth) error {
	if err := Valido(a); err != nil {
		return err
	}

	if err := CriptografaSenha(a); err != nil {
		return err
	}

	return s.repo.Create(a)
}

func (s *AuthService) ServLogin(a *model.Auth) error {
	return s.repo.AuthLogin(a)
}