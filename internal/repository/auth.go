package repository

import (
	"condominei/internal/model"
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthRepository struct { //cria uma structure chamada authRepository
	db *sql.DB //db está na main.go com as conf. do banco
}

func NewAuthRepository(conexao *sql.DB) *AuthRepository { //instancia AuthRepository
	return &AuthRepository{db: conexao} //retorna um ponteiro para AuthRepository
}




func (r *AuthRepository) Create(a *model.Auth) error {
	result, err := r.db.Exec(
		`INSERT INTO auth (nome, email, senha, status)
		 VALUES (?, ?, ?, ?)`,
		a.Nome,
		a.Email,
		a.Senha,
		a.Status,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	a.ID = uint64(id)
	return nil
}

func (r *AuthRepository) SenhaBancoNaStruct(a *model.Auth) error {

	err := r.db.QueryRow(

		`SELECT senha FROM auth WHERE email = ?`,
		a.Email, 
	).Scan(&a.SenhaBanco)

	if err != nil{

		return err

	}

	return nil

}

func (r *AuthRepository) AuthLogin(a *model.Auth) error {
	
	err := r.SenhaBancoNaStruct(a)

	if err != nil {

		return err

	}

	//fmt.Println(a.Senha," ",a.SenhaBanco)

	err = bcrypt.CompareHashAndPassword(		

		[]byte(a.SenhaBanco), 
		[]byte(a.Senha),

	)

	if err != nil{

		return errors.New("Email ou senha não conferem.")

	}

	
	return nil

}