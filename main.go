package main

import (
	"fmt"
	
)


func main() {
// 	var money map[string]int = map[string]int {
//  "dollars": 1000, 
//  "euros": 2000,
//  "apples": 3,
// 	}
// 	fmt.Println(money)

	money := map[string]int {
 "dollars": 1000, 
 "euros": 2000,
 "apples": 3,
	}
	el, status := money["euros"]
	//money["dollars"] = 5000
	delete(money, "apples") 
	fmt.Println(el, status)
	fmt.Println(money)
}