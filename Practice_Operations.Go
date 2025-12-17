package main


import "fmt"

func main() {
var intNum int = 32767 
intNum = intNum + 1
fmt.Println(intNum)

var floatNum float32 = 3.14 
fmt.Println(floatNum)

var floatNum32 float32 = 3.14 
var intNum32 int32 = 2 

var result float32 = floatNum32 + float32(intNum32)

fmt.Println(result) 

var intNum1 int = 3 
var intNum2 int = 2 
var result1 float32 = float32(intNum1) / float32(intNum2) 
fmt.Println(result1) 

fmt.Println(intNum1 / intNum2)
fmt.Println(intNum1 % intNum2)
var myBoolean bool = false fmt.Println(myBoolean) 

}
