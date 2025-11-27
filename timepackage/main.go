package main

import (
	"fmt"
	"time"
)

func main(){
	currentTime:=time.Now()
	fmt.Println("current time:",currentTime)
	fmt.Printf("Type of time %T\n",currentTime)

	formatted:=currentTime.Format("02-01-2006,3:04 PM")
	fmt.Println("Formatted time:",formatted)

	//add 1 more day in current time
	new_date:=currentTime.Add(24*time.Hour)
	fmt.Println("new date time: ",new_date)
	formatted_newdate:=new_date.Format("2006/01/02 Monday")
	fmt.Println("formatted_new_date time: ",formatted_newdate)
}