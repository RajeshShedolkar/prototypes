package main

import (
	"fmt"
	// "sync"
	gofakeit "github.com/brianvoe/gofakeit/v7"
)

func main() {
	fmt.Println("Ecommerce inventory")
	customers := GetCust(20)
	fmt.Println(customers)
}

type Customer struct {
	id           int
	name         string
	product_hold []int
}

// type Product struct {
// 	id int
// 	name string
// 	quantity  int
// }

func GetCust(num int) []Customer {
	customers := []Customer{}
	for i := 1; i <= 20; i++ {
		customers = append(customers, Customer{
			id:   i,
			name: gofakeit.Name(),
		})
	}
	return customers
}

// func AssignInvToCustomer()
// func AssignInventory(cust_num int, inve_num int){
// 	var wg sync.WaitGroup
// 	wg.Add(cust_num)
// 	var mu sync.Mutex
// 	Assign := func(curr_cust int){
// 		defer wg.Done()
// 		mu.Lock()
// 		if inve_num>0{
// 			fmt.Println(curr_cust, "Assigned Inventory", inve_num)
// 			inve_num--
// 		}
// 		mu.Unlock()
// 	}
// 	for i:=1; i++; i<=cust_num {
// 		go Assign(i, inve_num)
// 	}

// }
