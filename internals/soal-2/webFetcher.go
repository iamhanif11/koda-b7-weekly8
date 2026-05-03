package soal2

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func WebFetcher(url string, chn chan string, wg *sync.WaitGroup) {
	defer wg.Done()

	duration := time.Duration(rand.Intn(1000)) * time.Millisecond

	time.Sleep(duration)

	chn <- fmt.Sprintf("Fetched: %s", url)
}
