package main

import "fmt"

func main() {
	slc := []int{5, 2, 1}
	sum := 0
	for i, x := range slc {
		fmt.Println(i, x)
	}

	for _, x := range slc {
		sum = sum + x
		fmt.Println(sum)
	}
	name := ""
	xmap := map[int]string{1: "yash ", 2: "raj ", 3: "kohli"}
	for k, v := range xmap {
		fmt.Println(k)
		name = name + v
		fmt.Println(name)
	}

	//starting byte of rune
	//unicode point of rune
	for i, v := range "golang" {
		fmt.Println(i, string(v), v)
	}
}
