package main

import (
	"fmt"
	"strconv"
)

var age = 0
var number int

type Person struct {
	ID string
	Nama string
	Umur int
}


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

	// user := map[string]string {
	// 	"name": "toji",
	// 	"age": "25",
	// }

	// fmt.Printf("nama: %s\n", user["name"])
	// fmt.Printf("Umur: %s\n", user["age"])

	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	name, age := "budi", 30
	fmt.Println(name, age)

	numbs := [3]int{10, 20, 30}
	fmt.Print(numbs)

	usery := map[string]string {
		"name": "budiono",
		"lesgo": "helo",
	}

	val, exists := usery["lesgo"]
	fmt.Println(val, exists)

	users := []Person{
		{ID: "1", Nama: "Jajus", Umur: 10},
		{ID: "2", Nama: "Budi", Umur: 20},
		{ID: "3", Nama: "Dedi", Umur: 30},
	}

	activeUsers := []Person{}

	for _, user := range users {
		activeUsers = append(activeUsers, user)
	}

	for _, user := range activeUsers {
		switch user.Umur {
		case 20 :
			fmt.Println("DEWASA")
		case 30 :
			fmt.Println("TUA")
		default:
			fmt.Println("ANAK KECIL")
		}
	}
}