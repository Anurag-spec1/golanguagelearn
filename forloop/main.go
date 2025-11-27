package main

import (
	"fmt"
)

func main(){
	for i:=0 ; i <5;i++{
		fmt.Println("Numbers are",i)
	}

	counter:= 0
	for{
		fmt.Println("Infinite Loop")
		counter++

		if counter==5{
			break
		}
	}
}