package main

import "fmt"
import "rsc.io/quote"

func main() {
    fmt.Println("Iniciando o programa...")
    fmt.Println("")
    fmt.Println(quote.Go())
    fmt.Println("Programa finalizado!")
    fmt.Print("Pressione qualquer tecla para sair...")
    fmt.Scanln()
}