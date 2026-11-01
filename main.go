package main

import (
	"fmt"
	"strconv"
)

var age = 0
var number int


func main() {
	result := strconv.Itoa(65)
	fmt.Println(result)
	name := "toji"
	fmt.Println("Hello World", name)
	fmt.Printf("%s halo", name)
	fmt.Println(age)
	fmt.Printf("Age: %d\n", age)
	fmt.Println(number)

	value, err := strconv.Atoi("80")
	if err != nil {
		fmt.Println("invalid number:", err)
		return;
	}

	fmt.Println(value + 10)

	array := []int{1, 2, 3}
	array = append(array, 20)
	fmt.Println(array)

	for _, number := range array {
		fmt.Println(number)
	}

	user := map[string]string {
		"name": "toji",
		"age": "25",
	}

	fmt.Printf("nama: %s\n", user["name"])
	fmt.Printf("Umur: %s\n", user["age"])
	
}