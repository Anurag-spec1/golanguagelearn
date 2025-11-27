package main

import (
	"encoding/json"
	"fmt"
)

type Person struct{
	Name string `json:"name"`
	Age   int `json:"age"`
	IsAdult  bool  `json:"is_adult"`
}

func main(){
	fmt.Println("Learning Json")
	person:=Person{Name: "Anurag",Age: 34,IsAdult: true}
	fmt.Println("Person data is :",person)

	//coverting person into json encoding (Marshalling)
	jsonData,_:=json.Marshal(person)

	fmt.Println("Person data is :",string(jsonData))

	//decoding unmarshaling

	var persondata Person
	err:=json.Unmarshal(jsonData,&persondata)
	if err!=nil {
		fmt.Println("Error unmarshalling ",err)
		return
	}
	fmt.Println("Person data is :",persondata)
}