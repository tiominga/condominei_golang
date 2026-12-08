package repository

import (
	"condominei/internal/model"
	"database/sql"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(conexao *sql.DB) *AuthRepository {
	return &AuthRepository{db: conexao}
}

//EmailExists retorna 1 caso o email exista e 0 caso não exista.
func (r *AuthRepository) EmailExists(a *model.Auth) (int,error){
	var tot int

	err := r.db.QueryRow(
		`SELECT count(id) as tot FROM auth WHERE email = ?`,
		a.Email,
	).Scan(&tot)

	if err != nil {

		return 1,err
	}

	return tot,nil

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

// Busca a senha no banco pelo e-mail e preenche na struct
func (r *AuthRepository) FindByEmail(a *model.Auth) error {
	return r.db.QueryRow(
		`SELECT id,senha FROM auth WHERE email = ?`,
		a.Email,
	).Scan(&a.ID,&a.SenhaBanco)
}
