package main

import (
    "fmt"
    "os"
)

// Esta struct é uma struct chamada Page que tem dois campos: Title de tipo string e Body de tipo []byte (ponteiro para um array de bytes).
type Page struct {
    Title string
    Body  []byte
}

// Esta função salva a página no arquivo e retorna um valor de tipo error, se houver algum erro.
func (p *Page) save() error {
    filename := p.Title + ".txt"
    return os.WriteFile(filename, p.Body, 0600)
}

// Esta função carrega a página do arquivo e retorna um ponteiro para Page e um valor de tipo error, se houver algum erro.
func loadPage(title string) (*Page, error) {
    filename := title + ".txt"
    body, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }
    return &Page{Title: title, Body: body}, nil
}

// Esta função é a função principal que cria uma nova página e salva em um arquivo.
func main() {
    p1 := &Page{Title: "TestPage", Body: []byte("Esta é uma página de teste.\nE mais uma linha.")}
    p1.save() // Salva o arquivo
    p2, _ := loadPage("TestPage") // Carrega o arquivo
    fmt.Println(string(p2.Body)) // Imprime o conteudo do arquivo no terminal
}