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
	//countWithoutMutex()
	CountWithMutex()

}
func countWithoutMutex(){
	count := 0
	//i := 1
	increment := func(i int){
		fmt.Println("count before increment: ", count, "Iteration: ", i)
		count++
		fmt.Println("count after increment: ", count, "Iteration: ", i)
		fmt.Println("--------------------------------")
	}
	var wg sync.WaitGroup
	for i:=1; i<=10;i++{
		go increment(i)
	}
	wg.Add(10)
	fmt.Println("final count", count)
	wg.Wait()	
	defer wg.Done()
}


func CountWithMutex(){
	count := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	increment := func(i int){
		defer wg.Done()
		mu.Lock()
			fmt.Println("count before increment: ", count, "Current Iteration: ", i)
			count++
			fmt.Println("count before increment: ", count, "Current Iteration: ", i)
			fmt.Println("--------------------------------")
		mu.Unlock()
	}
	
	wg.Add(10)
	for i:=1; i<11;i++{
		go increment(i)
	} 
	
	wg.Wait()
	
	fmt.Println("Final Count Value: ", count)
}