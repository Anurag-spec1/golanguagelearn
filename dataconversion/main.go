package main

import(
	"fmt"
	"strconv"
)

func main(){
var num int =18
fmt.Println("Number is ",num)
fmt.Printf("Type of num is %T\n",num)

var data float64=float64(num)
fmt.Println("Number is ",data)
fmt.Printf("Type of num is %T\n",data)

data+=8.934
fmt.Println("Number is ",data)

num=123
str:=strconv.Itoa(num)
fmt.Println("Number is ",str)
fmt.Printf("Type of num is %T\n",str)

number:="1234"
numbern,_:=strconv.Atoi(number)
fmt.Println("Number is ",numbern)
fmt.Printf("Type of num is %T\n",numbern)

num2:="3.14"
numnew,_:=strconv.ParseFloat(num2,64)
fmt.Println("Number is ",numnew)
fmt.Printf("Type of num is %T\n",numnew)

}