package main

import (
	"fmt"
	"strconv"
)

func main() {
	myIntVar2 := 42

	fmt.Println(myIntVar2)

	{
		intVal := 22
		str := fmt.Sprintf("%d", intVal)
		fmt.Println(str)
		intVal1, err := strconv.ParseInt("12345", 0, 64)
		fmt.Println(intVal1, err)

	}
}
