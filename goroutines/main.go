package main

import (
	"fmt"
	"time"
)

func sayhello(){
	fmt.Println("Hello Anurag")
	time.Sleep(2000*time.Millisecond) //simulating some work
	fmt.Println("Say hello function ended") // will w8 2 seconds then execute
}

func sayhi(){
	fmt.Println("Hii sarthak")
	time.Sleep(1000*time.Millisecond)
}

func main(){
	go sayhello()  // only sayhello() will run and then sayhi() will run after it completed
	go sayhi()   //but go sayhello() will allow both the function execute parallely or concurrently

	//wait for a moment to allow the goroutines to finish
	time.Sleep(1000*time.Millisecond)
}