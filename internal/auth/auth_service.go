package auth

import (
	"golang.org/x/crypto/bcrypt"
)


func Valido(a Auth) error{

	return a.Validar()
}

func CriarSenha(a Auth) error {

	hash, err := bcrypt.GenerateFromPassword(
        []byte(a.Senha),
        bcrypt.DefaultCost,
    )

    if err != nil {
		a.Senha = string(hash)
        return err
    }

} 

func Cadastrar(a Auth) error{

	var eh_valido error

	eh_valido = Valido(a)

	if eh_valido == nil{

		CriarSenha(a)
		


	}


}