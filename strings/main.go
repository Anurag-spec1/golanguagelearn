package main

import (
	"fmt"
	"strings"
)

func main(){
	data:="apple,orange,banana,  anurag"
	parts:=strings.Split(data,",")
	fmt.Println(parts)

	str:="one two three four two five two"
	count:=strings.Count(str,"two")
	fmt.Println("count of two :",count)

	str1:="   hello,   go!    "
	trimmed:=strings.TrimSpace(str1)
	fmt.Println("trimmed :",trimmed)

	str2:="Anurag"
	str3:="Shrivastav"
	str4:="real"
	result:=strings.Join([]string{str2,str4,str3}," ")
	fmt.Println("combined :",result)
}