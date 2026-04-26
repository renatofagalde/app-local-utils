package main

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	fmt.Print("Digite a nova senha: ")
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		fmt.Println("\nErro ao ler a senha:", err)
		os.Exit(1)
	}
	fmt.Println()

	if len(bytePassword) == 0 {
		fmt.Println("Senha vazia, abortando.")
		os.Exit(1)
	}

	hash, err := bcrypt.GenerateFromPassword(bytePassword, bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Erro ao gerar hash:", err)
		os.Exit(1)
	}

	fmt.Println(string(hash))
}
