package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	// fmt.Println("WHAT IS YOUR NAME?")
	// var name string
	// fmt.Scan(&name)  // ek word hi lega space ke baad nhi lega
	// fmt.Println("MY NAME IS",name)

	//using bufio
	
	reader := bufio.NewReader(os.Stdin)
	name,_:=reader.ReadString('\n')
	fmt.Println("MY NAME IS",name)
}