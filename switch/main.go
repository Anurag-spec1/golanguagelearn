package main

import (
	"fmt"
)

func main(){
	day:=6
	switch day{
	case 1,6,9:
		fmt.Println("Monday")
	case 2,8,7:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Unknown Day")
	}
}