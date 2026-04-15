package calculator

import "fmt"

func Printer(sender, receiver string, amount, commission int) {
	fmt.Printf("========= Чек =========\n")
	fmt.Printf("Отправитель:%s\n", sender)
	fmt.Printf("Получатель:%s\n", receiver)
	fmt.Printf("Сумма:%d\n", amount)
	fmt.Printf("Комиссия: %d\n", commission)
	fmt.Printf("Итого: %d\n", amount+commission)
	fmt.Printf("=======================\n")

}
