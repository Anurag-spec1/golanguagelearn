package main

import (
"fmt"
"mylearning/myutil1"  //myutil1 is folder name where this myutil exists
)

func main() {
	fmt.Println("HELLO WORLD BY ANURAG")
	PrintMsg("ALWAYS THERE 4 U")

	myutilanurag.PrintMessage("Hello Baby")  //here myutilanurag is package name of another file 

	var name string = "Anurag"
	var version = "Latest version"
	fmt.Println(name)
	fmt.Println("version: ",version)

	//int,string,float32,float64,bool

	const pi = 3.14 //will be fixed can not be changed 
	fmt.Println(pi)

	personId :=321  //direct way to assign
	fmt.Println(personId)

	//concept of capitalisation

	var Public = "Data is publicaly available"  // here P is capital which means you can use this in other folders and packages
	var private ="Data is private"  //here p is small which means this is accesible onlyy in this folder

	fmt.Println(Public)
	fmt.Println(private)
}
