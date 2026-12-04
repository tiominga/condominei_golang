package auth

import (
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *AuthRepository
}

func NewAuthService(repo *AuthRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

func Valido(a *Auth) error {
	return a.ValidarAuth()
}

func CriptografaSenha(a *Auth) error {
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

func (s *AuthService) Insert(a *Auth) error {
	if err := Valido(a); err != nil {
		return err
	}

	if err := CriptografaSenha(a); err != nil {
		return err
	}

	return s.repo.Create(a)
}

func (s *AuthService) ServLogin(a *Auth) error {
	return s.repo.AuthLogin(a)
}