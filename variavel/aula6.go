package main

import "fmt"

//var x string = "Welcome!" <- mesmo se ela estiver aqui, ela é printada no console. //

func main() {
	var x string = "Welcome!"
	fmt.Println(x)
}

/*
O que este código faz?
Este código em Go declara uma variável string chamada "x" com o valor "Welcome!" e imprime esse valor no console.
mesmo com a função main vazia, a variável global "x" é acessível e seu valor é exibido corretamente.
*/
