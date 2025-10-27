package main

import "fmt"

type People interface {
	PrintDetails()
	WithdrawMoney(amount float64) float64
	RecieveMoney(amount float64) float64
}
type user struct {
	Name  string
	Age   int
	Money float64
}

func (obj user) WithdrawMoney(amount float64) float64 {
	obj.Money = obj.Money - amount
	return obj.Money

}
func (obj user) RecieveMoney(amount float64) float64 {
	obj.Money = obj.Money + amount
	return obj.Money
}

func (obj user) PrintDetails() {
	fmt.Printf("Name: %s\n", obj.Name)
	fmt.Printf("Age: %d\n", obj.Age)
	fmt.Printf("Money: %.2f\n", obj.Money)
}

func main() {
	var usr1 People = user{
		Name:  "Promi",
		Age:   27,
		Money: 104.6,
	}
	usr1.PrintDetails()
	usr1.RecieveMoney(100)
}
