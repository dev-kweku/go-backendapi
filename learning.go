package main

import (
	"fmt"
	"math"
	"math/rand"
)
type User struct{
	Name string
	Email string
	Age int
}

	func calculateScore(age int,activity int) int{
		baseScore:=age*activity

		if activity > 7{
			baseScore +=50
		}
		return baseScore
	}

func main(){
	var greetings string="Hello world"
	firstChar:=greetings[0]
	fmt.Println(firstChar)

	fmt.Println(calculateCircle(20))

	randomNum:=rand.Intn(100)
	fmt.Println(randomNum)

	user:=User{
		Name:"Degraft frimponmg",
		Email:"frimp@mail.com",
		Age:25,
	}

	score := calculateScore(user.Age,8)
	fmt.Println("User : %s, Score: %d\n",user.Name,score)
	var a,b float64
	var operator string


	fmt.Print("Enter first Number :")
	fmt.Scanln(&a)


	fmt.Print("Enter operator (+,-,*,/,%,^ fpr power): ")
	fmt.Scanln(&operator)

	fmt.Print("Enter second Number:")
	fmt.Scanln(&b)


	var result float64
	switch operator{
	case "+":
		result=a+b
	case "-":
		result=a-b
	case "*":
		result=a*b
	case "/":
		if b!=0{
			result=a/b
		}else{
			fmt.Println("Error: Division by zero")
			return
		}

	case "%":
		result=float64(int(a) % int(b))

	case "^":
		result=math.Pow(a,b)

	default:
		fmt.Println("Error invalid operation")
		return
	}

		fmt.Printf("\nResult : %.2f %s %.2f = %.2f\n",a,operator,b,result)
		

}

func calculateCircle(radius float64)(area float64,circumference float64){
	area=math.Pi*math.Pow(radius,2)
	circumference=2*math.Pi*radius
	return
}