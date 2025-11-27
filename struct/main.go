package main

import(
	"fmt"
)

type Person struct{
	Firstname string
	Lastname string
	Age int
}

type Contact struct{
	Email string
	Phone string
}

type Address struct{
	House int
	Area string
	State string
}

type Employee struct{
	Person_Details Person
	Person_Contact Contact
	Person_Address Address
}

func main(){
var anurag Person
fmt.Println("Anurag Person : ", anurag)
anurag.Firstname="Anurag"
anurag.Lastname="Shrivastav"
anurag.Age=20
fmt.Println("Anurag Person : ", anurag)

//new method
person1:=Person{
	Firstname: "Mohoit",
	Lastname: "Raj",
	Age: 26,
}

fmt.Println("Person : ", person1)

//new method

var person2=new(Person)
person2.Firstname="Madam"
person2.Lastname="Ji"
person2.Age=26

fmt.Println("Personk : ", *person2)

//creating employee
var emp1 Employee
emp1.Person_Details=Person{
	Firstname: "Bholu",
	Lastname: "Lala",
	Age: 18,
}
emp1.Person_Contact.Email="anurag13360@gmail.com"
emp1.Person_Contact.Phone="8757772761"

emp1.Person_Address.House=10
emp1.Person_Address.Area="Chhapra"
emp1.Person_Address.State="Bihar"

fmt.Println("Employee 1 :",emp1)
fmt.Println("Employee 1 :",emp1.Person_Contact)
fmt.Println("Employee 1 :",emp1.Person_Address)
fmt.Println("Employee 1 :",emp1.Person_Details)
}