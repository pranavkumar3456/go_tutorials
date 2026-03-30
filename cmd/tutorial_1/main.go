package main

import "fmt"
import "unicode/utf8"

func main(){
     var intNum int16
     fmt.Println(intNum)

     var floatNum float64
     fmt.Println(floatNum)

     var intNum1 int16 = 3
     var intNum2 int16 = 2
     fmt.Println(intNum1/intNum2)
     fmt.Println(intNum%intNum2)

     var hellostring string = "hello \n world"
     fmt.Println(hellostring)

     var hellostring1 string = "hello" + " " + "world"
     fmt.Println(hellostring1)

     fmt.Println(len("test"))

     fmt.Println(utf8.RuneCountInString("^"))

     var myRune rune = 'a'
     fmt.Println(myRune)

     var myBoolean bool = true
     fmt.Println(myBoolean)

     var myintvalue int
     fmt.Println(myintvalue)

     var mydate = "test"
     fmt.Println(mydate)

     myvalue := "value without using var"
     fmt.Println(myvalue)


     var int1, int2, int3  int = 1,2,3
     fmt.Println(int1,int2,int3)

     var1, var2, var3 := 4,5,6
     fmt.Println(var1,var2,var3)

     const myconstant string = "hello constant"
     fmt.Println(myconstant)

     const pivalue string = "3.14"
     fmt.Println(pivalue)
     }
