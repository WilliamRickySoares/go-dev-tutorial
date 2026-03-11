package main

import "fmt"

func main() {
    var name string
    fmt.Print("Digite seu nome: ")
    fmt.Scanln(&name)
    fmt.Println("================================================")
    fmt.Println("")
    fmt.Println("Hello,", name)
    fmt.Println("")
    fmt.Println("================================================")
    fmt.Println("Pressione qualquer tecla para sair")
    fmt.Scanln()
}