package main

import "calculator/internal/calculator"

func main() {
	sender := "Sherali"
	receiver := "Alisher"
	amount := 500_000
	commission := amount * 10 / 1000
	calculator.Printer(sender, receiver, amount, commission)
}
