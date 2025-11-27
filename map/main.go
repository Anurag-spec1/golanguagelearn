package main

import(
	"fmt"
)

func main(){
	//name is mapping with grade
	students:=make(map[string]int)

	students["Anurag"]=100
	students["Harry"]=90
	students["Mohit"]=80

	fmt.Println("Marks of Anurag :",students["Anurag"])
	//updating
	students["Anurag"]=60
	fmt.Println("Marks of Anurag :",students["Anurag"])
	//deleting
	delete(students,"Anurag")
	fmt.Println("Marks of Anurag :",students["Anurag"])

	//check if key exists
	grades,exists:= students["Lomari"]
	fmt.Println("Grades of lomari :",grades)
	fmt.Println("Lomari exists :",exists)

	//unordered

	for index,value :=range students{
		fmt.Printf("Key is %s and marks is %d\n",index,value)
	}

	//another way of ccreating map 

	person:=map[string]int{
		"MOHIT": 90,
		"BABU": 80,
		"RAJ" :70,
	}

	for index,value :=range person{
		fmt.Printf("Key is %s and marks is %d\n",index,value)
	}

}