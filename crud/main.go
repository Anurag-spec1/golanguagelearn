package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"strings"

	// "io/ioutil"
	"net/http"
)

func performgetrequest(){
	res,err:=http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err!=nil{
		fmt.Println("Error getting : ",err)
		return
	}

	if res.StatusCode!=http.StatusOK{
		fmt.Println("Error in getting response >>>", res.Status)
		return
	}

	// data,err:=ioutil.ReadAll(res.Body)
	// if err!=nil{
	// 	fmt.Println("Error reading : ",err)
	// 	return
	// }
	// fmt.Println("Data :",string(data))


	var todo Todo
	err = json.NewDecoder(res.Body).Decode(&todo)
	if err!=nil{
		fmt.Println("Error while decoding : ",err)
		return
	}

	fmt.Println("Todo : ",todo)
}


func performpostrequest(){
	todo:= Todo{
		UserId:23,
		Title:"Hello Anurag",
		Completed: true,
	}

	//convert todo to json(marhal)
	jsondata,err:=json.Marshal(todo)
	if err!=nil{
		fmt.Println("Error marshalling : ",err)
		return
	}

	//convert json data to string
	jsonstring:=string(jsondata)

	//convert string to reader
	jsonreader:=strings.NewReader(jsonstring)

	myurl:="https://jsonplaceholder.typicode.com/todos"
	res,err:=http.Post(myurl,"application/json",jsonreader)
	if err!=nil{
		fmt.Println("Error sending request : ",err)
		return
	}

	defer res.Body.Close()

	data,_:=ioutil.ReadAll(res.Body)
	fmt.Println("Response : ",string(data))
}

func performupdate(){
	todo:= Todo{
		UserId:23789,
		Title:"Hello Anurag go lang",
		Completed: false,
	}

	//convert todo to json(marhal)
	jsondata,err:=json.Marshal(todo)
	if err!=nil{
		fmt.Println("Error marshalling : ",err)
		return
	}

	//convert json data to string
	jsonstring:=string(jsondata)

	//convert string to reader
	jsonreader:=strings.NewReader(jsonstring)

	const myurl = "https://jsonplaceholder.typicode.com/todos/1"

	//create put request
	req,_:=http.NewRequest(http.MethodPut,myurl,jsonreader)

	req.Header.Set("Content-type","application/json")

	//send the request

	client:=http.Client{}
	res,_:=client.Do(req)

	defer res.Body.Close()
	
	data,_:= ioutil.ReadAll(res.Body)
	fmt.Println("Response : ",string(data))
	fmt.Println("Response status: ",res.Status)
}

func performdelete(){
	const myurl = "https://jsonplaceholder.typicode.com/todos/1"

	//create delete request

	req,_:=http.NewRequest(http.MethodDelete,myurl,nil)
	client:=http.Client{}
	res,_:=client.Do(req)

	defer res.Body.Close()
	
	data,_:= ioutil.ReadAll(res.Body)
	fmt.Println("Response : ",string(data))
	fmt.Println("Response status: ",res.Status)

}




type Todo struct{
	UserId   int  `json:"userId"`
	Id       int  `json:"id"`
	Title    string  `json:"title"`
	Completed bool `json:"completed"`
}

func main(){
	fmt.Println("Learning crud >>>")
	// performgetrequest()
	// performpostrequest()
	// performupdate()
	performdelete()
}