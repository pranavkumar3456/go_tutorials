package main

import (
     "errors"
     "fmt"
)

func main(){
	var printvalue string = "hello function"
	printMe(printvalue)

	var numerator int = 11
	var denominator int = 5
	result,rem,err := intDivision(numerator, denominator)

	switch {
	   case err!=nil:
		fmt.Printf(err.Error())
	   case rem==0:
		fmt.Printf("The result of two integer division is %v ",result)
           default:
	        fmt.Printf("The result of the integer division is %v and remainder is %v", result, rem)
        }

	switch rem{
	
	case 0:
		fmt.Printf("the division was exact")
	case 1,2:
		fmt.Printf("the division was close")
	default:
		fmt.Printf("The division was not close")

        }
}

func printMe(printvalue string){
	fmt.Println(printvalue)
}

func intDivision( numerator int, denominator int) (int,int,error){

	var err error
	if denominator ==0{
		err = errors.New("Cannot divide by zero")
		return 0,0, err
	}
	var result int = numerator/denominator
	var rem int = numerator%denominator
	return result, rem, err

}
