package main

import (
	"errors"
	"fmt"
)

func greet(name string) string {
	return "halo " + name
}

func multipleReturn() (int, string) {
	return 1, "jasutoji"
}

func divide(a, b float32) (float32, error) {
	if b == 0 {
		return 0, errors.New("Tidak bisa di bagi 0")
	}

	return a / b, nil
}

var ErrUserNotFound = errors.New("User not found")

func findUser(id int) (string, error) {
	if id != 1 {
		return "", fmt.Errorf(
			"find user with ID %d: %w",
			id,
			ErrUserNotFound,
		)
	}

	return "Jasutoji", nil
}

func counter() func() int {
	count := 0

	return func() int {
		count++;
		return count
	}
}

func args(numbers ...int) int {
	total := 0

	for _, number := range numbers {
		total += number
	}

	return total
}

var ErrCheckout = errors.New("Insufficient Stock")

func checkout(price int, quantity int, stock int) (int, error) {
	if price < 0 {
		return 0, errors.New(
			"price cannot be negative",
		)
	}

	if quantity <=0 {
		return 0, errors.New(
			"Quantity should not be below 1",
		)
	}

	if quantity > stock {
		return 0, fmt.Errorf(
			"Checkout failed: %w",
			ErrCheckout,
		)
	}

	total := quantity * price

	return total, nil
}

func main() {
	// fmt.Print("aow\n")

	// defer fmt.Print("woi")

	// fmt.Println(greet("jasutoji"))

	// id, name := multipleReturn()

	// fmt.Println(id, name)
	
	// result, err := divide(10, 0)

	// if err != nil {
	// 	fmt.Println("error : ", err)
	// } else {
	// 	fmt.Println("result", result)
	// }

	// users, err := findUser(0)

	// if err != nil {
	// 	if errors.Is(err, ErrUserNotFound) {
	// 		fmt.Println("HTTP 404: User not found")
	// 		return
	// 	}

	// 	fmt.Println("HTTP 500: Internal server error")
	// }

	// fmt.Println(users)

	// next := counter()

	// fmt.Println(next())
	// fmt.Println(next())
	// fmt.Println(next())

	// fmt.Println(args(1, 2, 3, 4, 5))

	defer fmt.Println("Checkout berhasil!")

	items, err := checkout(-1, 5, 9)

	if err != nil {
		if errors.Is(err, ErrCheckout) {
			fmt.Println("not enough stock")
			return
		}

		fmt.Println("err: ", err)
	}

	fmt.Println("total", items)


}