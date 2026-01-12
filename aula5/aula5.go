package main

import "fmt"

func main() {
	var name string = "carla" // Não precisa declarar o tipo //
	var idade int = 30
	var versao float32 = 2.2
	fmt.Println("Olá Dr.", name, "hoje sua idade é", idade)
	fmt.Println("Este programa está na versão", versao)
}

/*
O Go diferente de outras linguagens não precisa que você declare o tipo
da variável, ele é capaz de inferir o tipo da variável a partir do valor
atribuído a ela.
Exemplo:
	var name = "carla"
	var idade = 30
	var versao = 2.2
Neste caso o Go irá inferir que name é uma string, idade é um int e versao é um float32.

Desta forma também funcionaria perfeitamente.
func main(){
var nome = "carla"
var idade = 30
var versao = 2.2
fmt.Println("Olá Dr.", nome, "hoje sua idade é", idade)
fmt.Println("Este programa está na versão", versao)
}

*/
