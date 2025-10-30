package main
import (
	"fmt"
)

func main(){

	// learning functions
	fmt.Println(add(30,40))
	calculations:=calculate(2,4)
	fmt.Printf("calculate(2,4)=%d\n",calculations)

}

func add(numberOne int,numberTwo int)int{
	return numberOne+numberTwo 
}

func multiply(x,y int) int{
	return x*y
}

func calculate(a,b int)int{
	sum:=add(a,b)
	product :=multiply(a,b)
	return sum+product
}

func processUser(name string,age int,isActive bool,height float64){
	fmt.Printf("User: %s,Age:%d,Active:%t,Height: %.2f\n",name,age,isActive,height)
}

func printNumbers(numbers []int){
	for i,num :=range numbers{
		fmt.Printf("Number %d: %d\n",i+1,num)
	}
}

func printStudentGrades(grades map[string]int){
	for name,grade := range grades{
		fmt.Printf("%s: %d\n",name,grade)
	}
}