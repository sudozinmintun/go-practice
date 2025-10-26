package main

import "fmt"

func main() {
	var arr [5]int
	fmt.Println("Array:", arr)
	fmt.Println("Array 0 is:", arr[0])
	arr[0] = 42
	fmt.Println("Array 0 is:", arr[0])
	fmt.Println("Array length is:", len(arr))

	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)

	var twoD [2][3]int
	for i := 0; i < 2; i++ {
		fmt.Println("2d row:", i)
		for j := 0; j < 3; j++ {
			twoD[i][j] = i + j
			fmt.Printf("twoD[%d][%d] = %d\n", i, j, twoD[i][j])
		}
	}
	fmt.Println("2d:", twoD)
}
