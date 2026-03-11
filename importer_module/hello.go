package main

import (
    "fmt"
    "greetings" // Importa o módulo greetings
)

func main() {
    // Recupera um mensagem de saudação e imprime no terminal.
    message := greetings.Hello("NOVO MODULO")
    fmt.Println(message)
}


