package main

import "fmt"

func main() {
	fmt.Println("Maps")

	mp := make(map[string]float64)

	mp["IOC"] = 130.50
	mp["INFY"] = 1240.60
	mp["TVS"] = 3420.35

	fmt.Println("Map contents:", mp)

	value, exist := mp["TVS"]

	if !exist {
		fmt.Println("Key 'TVS' does not exsit in the map.")
		return
	} else {
		fmt.Println("Value for 'TVS': ", value)
	}

	delete(mp, "IOC")
	fmt.Println("Map contents:", mp)

}
