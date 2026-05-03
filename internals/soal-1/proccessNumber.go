package soal1

import "fmt"

func ProccessNumber(n []int) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Error: %v\n", r)
		}
	}()

	if n == nil {
		return fmt.Errorf("No data provided")
	}

	if len(n) == 0 {
		panic("empty list provided")
	}

	for _, num := range n {
		result := num * 2
		fmt.Printf("Number: %d x 2 = %d\n", num, result)
	}
	return nil
}
