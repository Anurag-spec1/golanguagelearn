package main

import (
	"fmt"
)

func modifyvaluebyreference(num *int){
	*num=*num * 10
}

func main(){
	num:=2
	// var ptr *int
	ptr:=&num

	fmt.Println("Num has value",num)
	fmt.Println("Num has value",*ptr)
	fmt.Println("Pointer contains",ptr)

	value :=10
	modifyvaluebyreference(&value)
	fmt.Println("Value contains :",value)
}