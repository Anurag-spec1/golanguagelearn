package main

import (
	"fmt"
)
//slices are simply dynamic array
func main(){
	// numbers:=[]int{1,2,3,4,5}
	// numbers=append(numbers, 6,7,8,9,10,11)
	// fmt.Println(numbers)
	// fmt.Printf("Data type : %T\n",numbers)

	numbers:=make([]int,3,5)  //make funcn used to give size and capacity to slice according to ur choice

	numbers=append(numbers, 4)
	numbers=append(numbers, 5)
	numbers=append(numbers, 6) // capacity will become double if maximum length is full(5 will become 10)

	fmt.Println("Slice:",numbers)
	fmt.Println("Length:",len(numbers))
	fmt.Println("Capacity:",cap(numbers))
}