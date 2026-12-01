package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func main() {
	var arr [5]int

	arr[0] = 10
	arr[1] = 20
	arr[2] = 30
	arr[3] = 40
	arr[4] = 50

	fmt.Println("Array element")
	for i := 0; i < len(arr); i++ {
		fmt.Println((arr[i]))
	}

	p1 := Person{}
	p1.Name = "John"
	p1.Age = 25

	p2 := Person{Name: "Alice", Age: 30}

	fmt.Println(p1, p2)
}
