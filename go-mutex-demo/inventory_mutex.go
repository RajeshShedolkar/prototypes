package main

import (
	"fmt"
	gofakeit "github.com/brianvoe/gofakeit/v7"
	"sync"
)

func main() {
	fmt.Println("Ecommerce inventory")
	customers := GetCust(20)
	product := Product{
		id:       1,
		name:     "Washing Machine",
		quantity: 10,
	}
	fmt.Println(customers)
	cust := AssignInventory(customers, product)
	fmt.Println(cust)
}

func AssignInventory(customers []Customer, product Product) []Customer {
	var wg sync.WaitGroup
	var mu sync.Mutex

	n := len(customers)
	wg.Add(n)

	assign := func(curr_cust *Customer, prod *Product) {
		defer wg.Done()
		mu.Lock()
		fmt.Println("-------------START---------------------")
		if prod.quantity > 0 {
			curr_cust.product_hold = append(curr_cust.product_hold, prod.id)
			prod.quantity--
			fmt.Println("received product to: ", *curr_cust)
		} else {
			fmt.Println(curr_cust, "Out of Stock!!!")
		}
		fmt.Println("--------------END--------------------")
		mu.Unlock()
	}

	for i := 0; i < n; i++ {
		go assign(&customers[i], &product)
	}

	wg.Wait()

	return customers
}

type Customer struct {
	id           int
	name         string
	product_hold []int
}

type Product struct {
	id       int
	name     string
	quantity int
}

func GetCust(num int) []Customer {
	customers := []Customer{}
	for i := 1; i <= num; i++ {
		customers = append(customers, Customer{
			id:   i,
			name: gofakeit.Name(),
		})
	}
	return customers
}
