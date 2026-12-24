package main

import "fmt"

func main() {
	// An array has a fixed length: this one always has five integers.
	numbers := [5]int{1, 2, 3, 4, 5}
	fmt.Println("array:", numbers)
	fmt.Println("array length:", len(numbers))

	// A slice can grow. This nil slice starts with length and capacity zero.
	var ids []string
	fmt.Println("empty slice:", ids, "length:", len(ids), "capacity:", cap(ids))

	ids = append(ids, "x")
	ids = append(ids, "y")
	fmt.Println("slice after append:", ids, "length:", len(ids), "capacity:", cap(ids))

	for index, id := range ids {
		fmt.Printf("ids[%d] = %s\n", index, id)
	}
}
