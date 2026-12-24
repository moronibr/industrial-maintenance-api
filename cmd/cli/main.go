package main

import (
	"fmt"

	"github.com/moronibr/industrial-maintenance-api/internal/banco"
)

func main() {

	db, err := banco.Conectar()
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	defer db.Close()
	fmt.Println("Banco conectado")

	fmt.Println("Olá, Seja Bem-Vindo(a)")

	for {
		opcao := 0
		fmt.Println("=== Manutenção Industrial ===")
		fmt.Println("1. Equipamentos")
		fmt.Println("2. Ordens de Serviço")
		fmt.Println("3. Leituras")
		fmt.Println("0. Sair")
		fmt.Scan(&opcao)
		switch opcao {
		case 1:
			menuEquipamentos(db)
		case 2:
			fmt.Println("Ordens de Serviço")
		case 3:
			fmt.Println("Leituras")
		case 0:
			return
		default:
			fmt.Println("Opção Inválida")
		}
	}
}
