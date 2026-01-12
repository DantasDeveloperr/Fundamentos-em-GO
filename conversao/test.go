package main

import "fmt"

func main() {
	a := 10
	b := "name"
	c := float64(a)
	fmt.Printf("O valor de C é: %g e o valor de B é: %s", c, b)
}

//usando este tipo de syntaxe, podemos converter tipos de dados em Go. No exemplo acima, convertemos a variável 'a' do tipo int para float64 e armazenamos o resultado na variável 'c'. Em seguida, usamos fmt.Printf para formatar e imprimir os valores de 'c' e 'b'.
//Se eu fosse clarar com a variavel fora teria que usar o VAR fora do escopo. mas como usei a sintaxe curta, posso declarar e inicializar a variavel dentro do escopo da função main.
