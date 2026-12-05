package main

import "fmt"

type Bayar interface {
	bayar(jumlah int) string
}

type BankTransfer struct {
	nomorBank string
}

type Ewallet struct {
	nomorEWallet string
}

func (b BankTransfer) bayar(jumlah int) string {
	return fmt.Sprintln("Kamu bayar pakai bank: ", b.nomorBank, "| jumlah: ", jumlah)
}

func (b Ewallet) bayar(jumlah int) string {
	return fmt.Sprintln("Kamu bayar pakai e-wallet: ", b.nomorEWallet, "| jumlah: ", jumlah)
}

func Pembayaran(b Bayar, jumlah int) {
	fmt.Println(b.bayar(jumlah))
}

func main() {

	b1 := BankTransfer{
		nomorBank: "12019312",
	}

	b2 := Ewallet {
		nomorEWallet: "1021031",
	}

	Pembayaran(b1, 100000)
	Pembayaran(b2, 10000000)
	
}