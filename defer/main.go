package main

import(
	"fmt"
)

func add(a,b int) int{
	return a+b
}

//if multiple defer used then it will follow LIFO

func main(){
	fmt.Println("Starting of the program")
	data:=add(5,9)
	defer fmt.Println("Data is :",data)
	defer fmt.Println("Middle of the program") //will execute end of main
	fmt.Println("End of the program")
}