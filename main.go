package main

import "fmt"

func findMax(arr []int)int{
		max:=arr[0]

		for i:=1;i<len(arr);i++{
			if arr[i]>max {
				max=arr[i]
			}
		}
		return max
	}


func main()  {
	arr:=[]int{10,4,56,23,76,90,123,45,65,87}
	fmt.Println(findMax(arr))
}