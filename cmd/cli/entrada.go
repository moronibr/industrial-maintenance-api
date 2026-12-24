package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var leitor = bufio.NewReader(os.Stdin)

func lerTexto(pergunta string) string {

	fmt.Print(pergunta)

	texto, _ := leitor.ReadString('\n')
	return strings.TrimSpace(texto)

}

func lerNumero(pergunta string) int {
	numero, err := strconv.Atoi(lerTexto(pergunta))
	if err != nil {
		return -1
	}
	return numero
}

func lerOuManter(pergunta, atual string) string {
	novo := lerTexto(pergunta + " [" + atual + "]: ")
	if novo == "" {
		return atual
	}
	return novo
}
