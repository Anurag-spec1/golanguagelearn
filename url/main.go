package main

import (
	"fmt"
	"net/url"
)

func main(){
	fmt.Println("Learning url")
	myUrl:="https://example.com:8080/path/to/resource?key1=value1&key2=value2"
	fmt.Printf("Type of URL is %T\n",myUrl)

	parsedUrl,err:=url.Parse(myUrl)

	if err!=nil{
		fmt.Println("Can't parse URL",err)
		return
	}
	fmt.Printf("Type of Url: %T\n",parsedUrl)

	fmt.Println("Scheme :",parsedUrl.Scheme)
	fmt.Println("Host :",parsedUrl.Host)
	fmt.Println("Path :",parsedUrl.Path)
	fmt.Println("RawQuery :",parsedUrl.RawQuery)
}