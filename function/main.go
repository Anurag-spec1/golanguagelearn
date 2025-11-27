package main

import(
	"fmt"
)

func simplefunc(){
	fmt.Println("Hello simple function")
}

func add(a,b int) int{
	return a + b
}

func minus(a,b int) (result int){
	result = b-a
	return
}

func main(){
	fmt.Println("We are learning functions concept")

	simplefunc()
	fmt.Println("The sum of 2 and 4 is",add(2,4))
	fmt.Println("The minus of 2 and 4 is",minus(2,4))
}