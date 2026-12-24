package main

import "fmt"

func menuEquipamentos() {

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
			fmt.Println("Cadastrar")
		case 2:
			fmt.Println("Listar")
		case 3:
			fmt.Println("Editar")
		case 4:
			fmt.Println("Excluir")
		case 0:
			fmt.Println("Retornar ao menu principal")
			return
		default:
			fmt.Println("Opção Inválida")

		}
	}

}
