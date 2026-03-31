package main

import "fmt"

func main(){

	var intArr [3]int32   //array hold exactly 3 elements. length of array can't be change.
	intArr[1] = 123
	fmt.Println(intArr[0])
	fmt.Println(intArr[1:3])

        fmt.Println(&intArr[0])
        fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])

	var intnewArr [3]int32 = [3]int32{1,2,3}
	fmt.Println(intnewArr)

	intnewArr1 := [3]int32{1,2,3}
	fmt.Println(intnewArr1)

	intnewArr2 := [...]int32{4,5,6}
	fmt.Println(intnewArr2)

	var intslice []int32 = []int32{7,8,9}
	fmt.Println(intslice)
	fmt.Printf("The lenght of %v with capacity %v", len(intslice),cap(intslice))
	fmt.Println("")
	intslice = append(intslice,10)
	fmt.Println(intslice)
	fmt.Printf("The length of %v with capacity %v",len(intslice),cap(intslice))
        fmt.Println("")

	var intslice2 []int32 = []int32{11,12}
	intslice = append(intslice, intslice2...)
	fmt.Println(intslice)

//	var intslice3 []int32 = make(int32[],3,8)

        var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap)

	var myMap1 = map[string]uint8{"Adam":32, "Eve":42}
	fmt.Println(myMap1["Adam"])
	fmt.Println(myMap1["Eve"])

	var age,ok = myMap1["Adam"]
	delete(myMap1,"Adam")

	if ok{
		fmt.Printf("The age of %v is %v","Adam",age)
		fmt.Println("")
	}else{
		fmt.Printf("Invalid Name")
	}
        
	fmt.Println(myMap1)

        //Loop

	var myMap2 = map[string]uint8{"Pranav":29,"Rishav":32,"Ashutosh":32,"Nikhil":30}

	for name,age:= range myMap2{
		fmt.Printf("Name: %v, Age: %v\n",name,age)
	}
        
	for i,v := range intArr{
		fmt.Printf("Index: %v, Value: %v\n", i,v)
	}

        var i int = 0
	for i<10{
		fmt.Println(i)
		i++
	}
  
	var j int = 10
	for {
		if j >=20{
			break
		}
		fmt.Println(j)
		j++
	}

	
	for k:=0; k<10;k++{
		fmt.Println(k)
	}





}
