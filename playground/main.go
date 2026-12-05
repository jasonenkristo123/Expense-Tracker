package main

import (
	"fmt"
	"sync"
	"time"

)

type Human struct {
	name string
	age int
}

type Sender interface {
	send(message string) string
}

type Email struct {
	email string
}

type Sms struct {
	nomor string
}

func (e Email) send(message string) string {
	return fmt.Sprintf("Email: %s : %s\n", e.email, message)
}

func (s Sms) send(message string) string {
	return fmt.Sprintf("%s : %s\n", s.nomor, message)
}

func sendMessage(sender Sender, message string) {
	fmt.Println(sender.send(message))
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

func makeCoffee(pesanan string, mejaSaji chan string, wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(1 * time.Second)

	mejaSaji <- "Coffe " + pesanan + " siap!"
}

func makeFood(pesanan string, mejaSaji chan string, wq *sync.WaitGroup) {
	defer wq.Done()

	time.Sleep(2 * time.Second)

	mejaSaji <- "Makanan " + pesanan + " siap!"
}

func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}

	return b
}

func main() {
	email := Email{
		email: "Jasutoji@gmail.com",
	}

	sms := Sms{
		nomor: "12345678",
	}

	sendMessage(email, "Halo email")
	sendMessage(sms, "halo sms")

	mejaSaji := make(chan string);

	var wq sync.WaitGroup

	wq.Add(3)

	go makeFood("Burger", mejaSaji, &wq)
	go makeFood("Pizza", mejaSaji, &wq)
	go makeFood("Asem", mejaSaji, &wq)

	go func ()  {
		wq.Wait()
		close(mejaSaji)
	}()

	for hasil := range mejaSaji {
		fmt.Println(hasil)
	}

	max := Max(3, 10)

	fmt.Print(max)


	// mejaSaji := make(chan string)
	// var wg sync.WaitGroup

	// wg.Add(2)

	// go makeCoffee("latte", mejaSaji, &wg)
	// go makeCoffee("americano", mejaSaji, &wg)

	// go func ()  {
	// 	wg.Wait()
	// 	close(mejaSaji)
	// }()

	// for hasil := range mejaSaji {
	// 	fmt.Println(hasil)
	// } 


	// Humans := []Human{};

	// HumanList := []Human {
	// 	{ "Natsu", 17 },
	// 	{ "Isagi", 20 },
	// 	{ "Yoichi", 25},
	// }

	// for _, human := range HumanList {
	// 	Humans = append(Humans, human)
	// }

	// for i, val := range Humans {
	// 	fmt.Printf("Index: %d, Name: %s\n", i, val.name)
	// }

	// rect := Rectangle{
	// 	10,
	// 	10,
	// }

	// rect.describe();
	// area(&rect);
}