package main

import "fmt"

func main() {
	license := false
	age := 15

	Licencia(license, age)
}

func Licencia(license bool, age int) {
	if age > 15 && license {
		fmt.Println("Puedes conducir")
		return
	}

	fmt.Println("No puedes conducir")
}
