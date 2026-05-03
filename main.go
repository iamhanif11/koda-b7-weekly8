package main

import (
	"fmt"
	"sync"

	soal1 "github.com/iamhanif11/weekly-8/internals/soal-1"
	soal2 "github.com/iamhanif11/weekly-8/internals/soal-2"
	soal3 "github.com/iamhanif11/weekly-8/internals/soal-3"
	soal4 "github.com/iamhanif11/weekly-8/internals/soal-4"
)

func main() {
	fmt.Println("---Soal No.1---")
	err := soal1.ProccessNumber(nil)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	soal1.ProccessNumber([]int{})
	println()

	err = soal1.ProccessNumber([]int{1, 2, 3, 4, 5})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("---Soal No.2---")
	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://golang.org",
		"https://medium.com",
		"https://stackoverflow.com",
	}

	chn := make(chan string)
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go soal2.WebFetcher(url, chn, &wg)
	}
	go func() {
		wg.Wait()
		close(chn)

	}()

	for messages := range chn {
		fmt.Println(messages)
	}

	fmt.Println("Fetching Success")
	fmt.Println()

	fmt.Println("---Soal No.3---")

	manage := soal3.UserManager{
		Users: make(map[int]*soal3.User),
	}

	manage.AddUser(1, "Ucup")
	manage.AddUser(2, "Sulap")
	manage.AddUser(3, "Ucup")

	errAdd := manage.AddUser(1, "Ucup2")
	if err != nil {
		fmt.Println(errAdd)
	}

	user1, err1 := manage.GetUser(2)
	if err1 == nil {
		fmt.Printf("User: ID:%d, Nama:%s\n", user1.ID, user1.Name)
	}

	_, err2 := manage.GetUser(66)
	if err2 != nil {
		fmt.Println(err2)
	}

	println("---Soal No.4---")
	geometrics := []soal4.Geometric{
		soal4.Circle{Radius: 7},
		soal4.Rectangle{Width: 10, Height: 5},
		soal4.Circle{Radius: 10},
	}

	total := soal4.Calculator(geometrics)

	fmt.Printf("Hasil Perhitungan: %d bentuk adalah: %.2f\n", len(geometrics), total)
}
