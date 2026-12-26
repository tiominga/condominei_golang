package repository

import (
	"condominei/internal/model"
	"database/sql"
	"errors"
	"fmt"
)


type CondominioRepository struct{

	db * sql.DB

}


func NewCondominioRepository(conn *sql.DB ) *CondominioRepository{

	return &CondominioRepository{db : conn}

} 

//JaTem procura por qualquer campo e qualquer valor e se já estiver cadastrado retorna maior que 1
func (r *CondominioRepository) JaTem(field string,value string)(int,error){

	var tot int
	
	query := fmt.Sprintf(`SELECT count(id) FROM condominios WHERE %v = ? limit 1`,field)

	err := r.db.QueryRow(

		query,
		value,
	).Scan(&tot)

	if err != nil{

		return tot,err

	}

	return tot,nil

}

func (r *CondominioRepository) Create(c *model.Condominio) error{


	query := `INSERT INTO condominios (
			nome, razao_social, cnpj, email, telefone,
			cep, endereco, numero, complemento, bairro,
			cidade, estado, observacoes, status, criado_em, atualizado_em
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`

		result, err := r.db.Exec(
		query,
		c.Nome, c.RazaoSocial, c.CNPJ, c.Email, c.Telefone,
		c.CEP, c.Endereco, c.Numero, c.Complemento, c.Bairro,
		c.Cidade, c.Estado, c.Observacoes, c.Status,
	)

	if err != nil{

		return err

	}

	id,err := result.LastInsertId()
	
	if err != nil{

		return err

	}

	c.ID = uint64(id)
	return nil

}

func (r *CondominioRepository) List() ([]model.Condominio,error){ 

	var arr_condominios []model.Condominio

	query := `
		SELECT id, nome, razao_social, cnpj, email, telefone,
		       cep, endereco, numero, complemento, bairro,
		       cidade, estado, observacoes, status,
		       criado_em, atualizado_em
		FROM condominios
		ORDER BY nome
	`

	rows, err := r.db.Query(query)
	if err != nil{

		return nil,err

	}

	defer rows.Close()

	var c model.Condominio

	for rows.Next() {

		err := rows.Scan(

			&c.ID,
			&c.Nome,
			&c.RazaoSocial,
			&c.CNPJ,
			&c.Email,
			&c.Telefone,
			&c.CEP,
			&c.Endereco,
			&c.Numero,
			&c.Complemento,
			&c.Bairro,
			&c.Cidade,
			&c.Estado,
			&c.Observacoes,
			&c.Status,
			&c.CriadoEm,
			&c.AtualizadoEm,
		)


			if err != nil {
				return nil, err
			}

			arr_condominios = append(arr_condominios, c)
	}

		if err := rows.Err(); err != nil {
			return nil, err
		}

		return arr_condominios, nil
}

func (r *CondominioRepository) Edit(id int) (*model.Condominio,error){


	query := `SELECT * FROM condominios where id=?`	

	var c model.Condominio

	err := r.db.QueryRow(query,id).Scan(

			&c.ID,
			&c.Nome,
			&c.RazaoSocial,
			&c.CNPJ,
			&c.Email,
			&c.Telefone,
			&c.CEP,
			&c.Endereco,
			&c.Numero,
			&c.Complemento,
			&c.Bairro,
			&c.Cidade,
			&c.Estado,
			&c.Observacoes,
			&c.Status,
			&c.CriadoEm,
			&c.AtualizadoEm,

		)	

	if err != nil{

		return nil,err

	}

	return &c,nil

} 


func (r *CondominioRepository) GetById(ID uint64) (*model.Condominio,error){


	query := `select * from condominios where id = ?`

	var c model.Condominio

	err := r.db.QueryRow(query,ID).Scan(

		&c.ID,
		&c.Nome,
		&c.RazaoSocial,
		&c.CNPJ,
		&c.Email,
		&c.Telefone,
		&c.CEP,
		&c.Endereco,
		&c.Numero,
		&c.Complemento,
		&c.Bairro,
		&c.Cidade,
		&c.Estado,
		&c.Observacoes,
		&c.Status,
		&c.CriadoEm,
		&c.AtualizadoEm,
	)	
	
	
	if err != nil{

		return nil,errors.New("Erro ao retornar o Condomínio pelo id")
	}


	return &c,nil


} 



		


	

