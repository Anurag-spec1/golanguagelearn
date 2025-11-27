package main

import (
	"fmt"
)

func main(){
	//creating array and then adding values
	var name[5] string
	name[0]="Anurag"
	name[1]="Mohit"

	var numbers = [5]int{1,2,3,4,5}

	fmt.Println("Name of persons are",name)
	fmt.Println("Numbers are",numbers)

	//finding length of array
	fmt.Println("Length of numbers are",len(numbers))
}