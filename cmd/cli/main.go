package main

import "fmt"

func main() {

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
			fmt.Println("Equipamentos")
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
