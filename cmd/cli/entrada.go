package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var leitor = bufio.NewReader(os.Stdin)

func lerTexto(pergunta string) string {

	fmt.Print(pergunta)

	texto, _ := leitor.ReadString('\n')
	return strings.TrimSpace(texto)

}
