package main

import "fmt"

type Human struct {
	name string
	age int
}

type Rectangle struct {
	width, height float64
}

func (s *Rectangle) describe() {
	fmt.Println("Luas: ", s.width * s.height)
}

func area(s *Rectangle) {
	fmt.Println("Luas: ", s.width * s.height)
}

func main() {
	Humans := []Human{};

	HumanList := []Human {
		{ "Natsu", 17 },
		{ "Isagi", 20 },
		{ "Yoichi", 25},
	}

	for _, human := range HumanList {
		Humans = append(Humans, human)
	}

	for i, val := range Humans {
		fmt.Printf("Index: %d, Name: %s\n", i, val.name)
	}

	rect := Rectangle{
		10,
		10,
	}

	rect.describe();
	area(&rect);
}