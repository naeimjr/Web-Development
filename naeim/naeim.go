package main

import "fmt"

func main() {
	arr := [5]int{1, 2, 3, 4, 5} // array: always exactly 3
	fmt.Println(arr, len(arr))

	var ids [1]string // slice: empty for now
	fmt.Println(ids, len(ids))

	ids = append(ids, "x")
	ids = append(ids, "y")
	fmt.Println(ids, len(ids))

	for i, id := range ids {
		fmt.Println(i, id)
	}
}
