package manutencao

import (
	"database/sql"
)

type Equipamento struct {
	ID     int
	Nome   string
	Tipo   string
	Local  string
	Status string
}

func CriarEquipamento(db *sql.DB, e Equipamento) (Equipamento, error) {

	err := db.QueryRow(
		"INSERT INTO equipamentos (nome, tipo, local, status) VALUES ($1, $2, $3, $4) RETURNING id",
		e.Nome, e.Tipo, e.Local, e.Status,
	).Scan(&e.ID)

	if err != nil {
		return e, err
	}

	return e, nil

}
