//Nesta aula vamos usar a marmota, vamos usar o cogigo de antes.

package main

import "fmt"

const ebulicaoF = 212.0

func main() {
	tempF := ebulicaoF
	tempC := (tempF - 32) * 5 / 9
	fmt.Printf("A temperatura de ebulição da água em Fahrenheit é %.2f°F\n", tempF)
	fmt.Printf("A temperatura de ebulição da água em Celsius é %.2f°C\n", tempC)
}

//esta forma de escrirta do codigo é mais organizada e legível.
//É muito original do proprio Go
