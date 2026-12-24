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

func ListarEquipamentos(db *sql.DB) ([]Equipamento, error) {

	linhas, err := db.Query("SELECT id, nome, tipo, local, status FROM equipamentos ORDER BY id")

	if err != nil {
		return nil, err
	}

	defer linhas.Close()

	var lista []Equipamento

	for linhas.Next() {
		var e Equipamento
		err = linhas.Scan(&e.ID, &e.Nome, &e.Tipo, &e.Local, &e.Status)
		if err != nil {
			return nil, err
		}
		lista = append(lista, e)
	}

	err = linhas.Err()
	if err != nil {
		return nil, err
	}
	return lista, nil

}

func BuscarEquipamento(db *sql.DB, id int) (Equipamento, error) {

	var e Equipamento

	err := db.QueryRow(
		"SELECT id, nome, tipo, local, status FROM equipamentos WHERE id = $1",
		id,
	).Scan(&e.ID, &e.Nome, &e.Tipo, &e.Local, &e.Status)

	if err != nil {
		return e, err
	}

	return e, nil

}

func AtualizarEquipamento(db *sql.DB, e Equipamento) (int64, error) {
	resultado, err := db.Exec("UPDATE equipamentos SET nome = $1, tipo = $2, local = $3, status = $4 WHERE id = $5",
		e.Nome, e.Tipo, e.Local, e.Status, e.ID)
	if err != nil {
		return 0, err
	}

	return resultado.RowsAffected()
}

func ExcluirEquipamento(db *sql.DB, id int) (int64, error) {
	resultado, err := db.Exec("DELETE FROM equipamentos WHERE id = $1", id)
	if err != nil {
		return 0, err
	}

	return resultado.RowsAffected()
}
