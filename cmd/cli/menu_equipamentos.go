package main

import (
	"database/sql"
	"fmt"

	"github.com/moronibr/industrial-maintenance-api/internal/manutencao"
)

func menuEquipamentos(db *sql.DB) {

	for {
		opcao := 0
		fmt.Println("=== Equipamentos ===")
		fmt.Println("1. Cadastrar")
		fmt.Println("2. Listar")
		fmt.Println("3. Editar")
		fmt.Println("4. Excluir")
		fmt.Println("0. Retornar ao menu principal")
		fmt.Scan(&opcao)
		switch opcao {
		case 1:
			criarEquipamento(db)
		case 2:
			listarEquipamentos(db)
		case 3:
			editarEquipamento(db)
		case 4:
			excluirEquipamento(db)
		case 0:
			fmt.Println("Retornar ao menu principal")
			return
		default:
			fmt.Println("Opção Inválida")

		}
	}

}

func criarEquipamento(db *sql.DB) {

	var e manutencao.Equipamento

	e.Nome = lerTexto("Nome: ")
	e.Tipo = lerTexto("Tipo: ")
	e.Local = lerTexto("Local: ")
	e.Status = lerTexto("Status: ")

	e, err := manutencao.CriarEquipamento(db, e)

	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Equipamento cadastrado com o ID", e.ID)

}

func listarEquipamentos(db *sql.DB) {

	lista, err := manutencao.ListarEquipamentos(db)

	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	for _, e := range lista {
		fmt.Println(e.ID, e.Nome, e.Tipo, e.Local, e.Status)
	}

}

func editarEquipamento(db *sql.DB) {
	id := lerNumero("Qual o ID do equipamento? ")
	e, err := manutencao.BuscarEquipamento(db, id)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	e.Nome = lerOuManter("Nome", e.Nome)
	e.Tipo = lerOuManter("Tipo", e.Tipo)
	e.Local = lerOuManter("Local", e.Local)
	e.Status = lerOuManter("Status", e.Status)
	quantidade, err := manutencao.AtualizarEquipamento(db, e)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	if quantidade == 0 {
		fmt.Println("Não existe equipamento com o ID", id)
		return
	}
	fmt.Println("Equipamento atualizado")
}

func excluirEquipamento(db *sql.DB) {
	id := lerNumero("Qual o ID do equipamento que deseja excluir? ")
	quantidade, err := manutencao.ExcluirEquipamento(db, id)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	if quantidade == 0 {
		fmt.Println("Não existe equipamento com o ID", id)
		return
	}

	fmt.Println("Equipamento excluído")
}
