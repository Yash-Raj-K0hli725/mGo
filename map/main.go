package main

import (
	"fmt"
	"maps"
)

func main() {
	mMap := make(map[string]int)
	mMap["w"] = 5
	mMap["x"] = 20
	mMap["y"] = 40
	mMap["z"] = 80
	fmt.Println(mMap)
	delete(mMap, "x")
	fmt.Println(mMap)
	clear(mMap)
	fmt.Println(mMap)
	xmap := map[string]int{"z": 1, "y": 2, "x": 3}
	ymap := map[string]int{"z": 1, "y": 2, "x": 3}
	fmt.Println(xmap)

	k, ok := xmap["x"]
	if ok {
		fmt.Println("exists", ok, k)
	} else {
		fmt.Println("do not exist", ok)
	}
	fmt.Println("is map equals", maps.Equal(mMap, xmap))
	fmt.Println("is map equals", maps.Equal(ymap, xmap))
}
