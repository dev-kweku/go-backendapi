package main

import "fmt"

func main(){
	fmt.Println("Multiplication Table (1-5): ")

	for i :=1;i<=5;i++{
		for j :=1;j<=5;j++{
			fmt.Printf("%d x %d = %d\t",i,j,i*j)
		}
		fmt.Println()
	}

	matrix := [3][3]int{
		{1,2,3},
		{4,5,6},
		{7,8,9},
	}

	fmt.Println("\n2D array")
	for i := 0;i<len(matrix);i++{
		for j:=0;j<len(matrix[i]);j++{
			fmt.Printf("%d ",matrix[i][j])
		}
		fmt.Println()
	}

	// using range
	fmt.Println("\nRange with nested loops: ")
	for i,row :=range matrix{
		for j,value :=range row{
			fmt.Printf("matrix[%d][%d] = %d\n",i,j,value)
		}
	}

	fmt.Println("Continue  loop")
	for i := 0;i<10;i++{
		if i%2==0{
			continue 
		}
		fmt.Printf("i = %d\n",i)
	}

	// arrays
	fruit:=[]string{"apple","banana","cherry","date"}
	for i:=0;i<len(fruit);i++{
		fmt.Printf("%d: %s\n", i,fruit[i])
	}
	// complex condition
	username:="admin"
	password:="secret123"
	user_age:=25

	if(username=="admin"||username=="morderator")&& user_age>=18 &&password=="secret123"{
		fmt.Println("User access granted")
	}

	var age int 
	fmt.Println("How old are you?")
	fmt.Scanln( &age)
	if age >= 18{
		fmt.Println("You are an adult")
	}

	temperature :=25
	if temperature > 30{
		fmt.Println("It hot outside")
	}else{
		fmt.Println("It pleasant outside")
	}

	score := 85
	if score >=90{
		fmt.Println("Grade A")
	}else if score >= 80{
		fmt.Println("Grade B")

	}else if score >=70{
		fmt.Println("Grade C")
	}else{
		fmt.Println("Grade F")
	}

}