package main

import "fmt"

func main() {
	//nums := []int{1, 2, 3, 4, 5}
	booleans := []bool{true, false, true, true}
	langs := []string{"java", "C#", "kotlin", "golang"}
	printSlice(langs)
	printSlice(booleans)
}

func printSlice[T int | string | bool](s []T) { //or [T interface{}] similar to any
	for _, v := range s {
		fmt.Println(v)
	}
}

type queue[T int | string] struct { // use comparable
	elements []T
}
