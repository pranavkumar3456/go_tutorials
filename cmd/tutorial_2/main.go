package main

import (
     "errors"
     "fmt"
)

func main(){
	var printvalue string = "hello function"
	printMe(printvalue)

	var numerator int = 11
	var denominator int = 0
	var result,rem int = intDivision(numerator, denominator)
	if err!=0
	{
		fmt.Printf(err.Error()
	}
	else if rem == 0{
		fmt.Prinf("The result of two integer division is %v ",result)
	}
	else
	{
	fmt.Printf("The result of the integer division is %v and remainder is %v", result, rem)
        }
}

func printMe(printvalue string){
	fmt.Println(printvalue)
}

func intDivision( numerator int, denominator int) (int,int){

	var err error
	if denominator ==0{
		err = errors.New("Cannot divide by zero")
		return 0,0, err
	}
	var result int = numerator/denominator
	var rem int = numerator%denominator
	return result, rem, err

}
