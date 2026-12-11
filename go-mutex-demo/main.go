package main

import (
	"fmt"
	"sync"
)

func main(){
	var mu sync.Mutex
	balance := 10000
	var wg sync.WaitGroup
	withdraw := func(amount int){
		defer wg.Done()
		mu.Lock()
		if balance < amount{
			fmt.Println("balance not enough")
			mu.Unlock()
			return
		}
		balance -= amount
		mu.Unlock()
		fmt.Println("withdraw", amount, "balance", balance)
	}
	wg.Add(2)
	go withdraw(5000)
	go withdraw(7000)
	wg.Wait()
	fmt.Println("final balance", balance)

}