package main

import "fmt"

func main() {
	fmt.Println(add(20, 12))

	fmt.Println(getLang())

	lang1, lang2, boolean := getLang()

	fmt.Println(lang1, lang2, boolean)

	fun := func(x string) bool {
		if x == "token" {
			return true
		} else {
			return false
		}
	}
	refreshToken(fun)
	additionStuff := returnFn()
	fmt.Println(additionStuff(20, 20))
}
func add(a, b int) int {
	return a + b
}

// go functions can return multiple values
func getLang() (string, string, bool) {
	return "golang", "java", true
}

func refreshToken(task func(string) bool) {
	fmt.Println("lambda returns", task("token"))
}

func returnFn() func(x int, y int) int {
	return func(x int, y int) int {
		return x + y
	}
}
