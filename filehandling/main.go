package main

import (
	"fmt"
	"io/ioutil"
	// "os"
)

func main(){
// file,err:=os.Create("example.txt")
// if err!=nil{
// 	fmt.Println("Error while creating this :",err)
// }
// defer file.Close()

// content:="Its me Anurag"
// byte,err1:=io.WriteString(file,content)
// if err1 !=nil{
// 	fmt.Println("Error while writing file",err1)
// 	return
// }
// fmt.Println("Byte return is :",byte)
// fmt.Println("Successfully created file")



// file,err:=os.Open("example.txt")
// 	if err!=nil{
// 	fmt.Println("Error while writing file",err)
// 	return
// }
// defer file.Close()

// buffer:=make([]byte,1024)

// for{
// 	n,err:=file.Read(buffer)
// 	if err == io.EOF{
// 		break
// 	}
// 		if err!=nil{
// 	fmt.Println("Error while writing file",err)
// 	return
// }
// fmt.Println(string(buffer[:n]))
// }


content,err:=ioutil.ReadFile("example.txt")
	if err!=nil{
	fmt.Println("Error while writing file",err)
	return
}
fmt.Println(string(content))

}