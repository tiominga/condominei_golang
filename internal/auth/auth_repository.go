package auth

import "database/sql"

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) Create(a *Auth) error {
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