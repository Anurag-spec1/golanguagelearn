package main

import(
	"fmt"
)

func main(){
	age := 25
	name:= "Anurag"
	height:=6.25679969
	fmt.Println("Name: ",name," Age: ",age," Height",height)
	fmt.Printf("Name : %s\n",name)
	fmt.Printf("Age : %d\n",age)
	fmt.Printf("Height : %.4f\n",height)
	fmt.Printf("Type of name is : %T\n",name)
	fmt.Printf("Type of age is : %T\n",age)
	fmt.Printf("Type of height is : %T\n",height)
}