package main

import (
	"fmt"
)

func countResponseTimeRegressions(responseTimes []int32) int32 {
	// Write your code here
	var count int32 = 0
	var sum int64 = 0
	var avg int64 = 0
	for i, value := range responseTimes {

		if i < 1 {
			sum += int64(value)
			continue
		}

		avg = sum / int64(i)
		sum += int64(value)

		if int64(value) > avg {
			count++
		}
	}
	return count
}

func main() {
	responseTimes := []int32{100, 200, 150, 300}
	result := countResponseTimeRegressions(responseTimes)
	fmt.Println(result)

	responseTimes = []int32{0}
	result = countResponseTimeRegressions(responseTimes)
	fmt.Println(result)

	responseTimes = []int32{100}
	result = countResponseTimeRegressions(responseTimes)
	fmt.Println(result)
}
