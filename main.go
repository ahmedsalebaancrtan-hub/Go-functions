package main

import (
	
	"fmt"
	"strconv"
)


func main() {
greet()
greeteveryone("hooyo cosob")
greeteveryone("hi macalinkeeyga")
sum(10,16)
sum(20,90)

A := add(10,6)

fmt.Println(A)

no := ConvertedNumber(40)

fmt.Printf("%v , %T",  no , no)

no1 , err:= CovertStrinToNumber("90")

fmt.Println(no1 , err)

	
}

//single function

func greet() {
	fmt.Println("hi moma")
}
//function paramter
func greeteveryone(name string){
	fmt.Println("hi", name)
}


func sum(a int , b  int) {
	result := a+b

	fmt.Println(result)
}
//function return type


func  add(x int , y int) int {

	result := x*y

	return result
}

//function converted data type 

func ConvertedNumber(number int) string {
	convertedNo := strconv.Itoa(number)

	return convertedNo
}

func CovertStrinToNumber (str string) (int , error) {
	convert, err := strconv.Atoi(str)

	return convert, err
}