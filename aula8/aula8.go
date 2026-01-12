// pacote principal
package main

//importar função fmt
import "fmt"

//declaração da variavel CONST. ponto de ebulição em Fahrenheit
const ebulicaoF = 212.0

//função principal
func main() {

	var temF = ebulicaoF           // variavel do valor da temperatura em graus Fahrenheit
	var temC = (temF - 32) * 5 / 9 // variavel do valor da temperatura em graus Celsius

	fmt.Printf("Ponto de ebulição da água em Fahrenheit: %.2f°F\n", temF)
	fmt.Printf("Ponto de ebulição da água em Celsius: %.2f°C\n", temC)

}
