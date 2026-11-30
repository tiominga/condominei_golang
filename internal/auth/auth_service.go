package auth

import (
	"golang.org/x/crypto/bcrypt"
)


func Valido(a *Auth) error{

	return a.Validar()
}

func CriarSenha(a *Auth) error {

	hash, err := bcrypt.GenerateFromPassword([]byte(a.Senha), bcrypt.DefaultCost)

    if err != nil {		
        return err
    }

	a.Senha = string(hash)

	return nil

} 

func Insert(a *Auth) error{
	
	err_valido := Valido(a)

	if err_valido != nil{

		return err_valido
	}
	
	err_cria_senha := CriarSenha(a)

	if err_cria_senha != nil{

		return err_cria_senha

	}

	return nil

}