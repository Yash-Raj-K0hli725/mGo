package main

import "fmt"

// slice -> dynamic
func main() {
	//slice
	//creates slice with [0,0] with max capacity of 5
	var nums = make([]int, 2, 5) // make([]int, size,initial size)
	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	nums = append(nums, 4)
	nums = append(nums, 5)
	nums = append(nums, 6)
	fmt.Println(cap(nums), nums)

	var num = make([]int, len(nums))
	fmt.Println(num)      //prints slice
	fmt.Println(cap(num)) //shows max current capacity
	fmt.Println(len(num)) //shows length

	copy(num, nums)
	fmt.Println("copied num is", num)

	//slice operator -> :
	//fmt.Println(nums[0:4]) //[from:to]
	fmt.Println(nums[:4]) // same output
	name := "Yash"[:2]    // also works with String
	fmt.Println(name)
	//2D Slice
	var nums2D = [][]int{{1, 1}, {2, 2}}
	fmt.Println(nums2D)
}
