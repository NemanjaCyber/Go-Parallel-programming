package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

func readFile(filePath string) []int {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var array []int
	reader := bufio.NewReader(file)

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err.Error() != "EOF" {
			log.Fatal(err)
		}

		if len(line) == 0 {
			break
		}

		line = strings.TrimSpace(line)

		strNums := strings.Fields(line)
		for _, strNum := range strNums {
			num, err := strconv.Atoi(strNum)
			if err != nil {
				log.Fatal(err)
			}
			array = append(array, num)
		}

		if err != nil {
			break
		}
	}
	return array
}

func product(array []int, result *big.Int) {
	for _, num := range array {
		result.Mul(result, big.NewInt(int64(num)))
	}
}

func partialProduct(array []int, result *big.Int, mutex *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	partialResult := big.NewInt(1)
	for _, num := range array {
		partialResult.Mul(partialResult, big.NewInt(int64(num)))
	}

	mutex.Lock()
	result.Mul(result, partialResult)
	mutex.Unlock()
}

func splitArray(array []int, nrOfThreads int) [][]int {
	var segments [][]int
	arrayLen := len(array)
	splitSize := arrayLen / nrOfThreads

	for i := 0; i < nrOfThreads; i++ {
		startIdx := i * splitSize
		endIdx := startIdx + splitSize
		if endIdx > arrayLen {
			endIdx = arrayLen
		}

		if startIdx >= arrayLen {
			break
		}

		segments = append(segments, array[startIdx:endIdx])
	}

	return segments
}

func main() {
	filePath := os.Args[1]
	nrOfThreads, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatalf("USAGE: " + os.Args[0] + " <filePath> <nrOfThreads>")
	}

	if nrOfThreads <= 0 {
		runtime.GOMAXPROCS(1)
	} else if nrOfThreads >= 16 {
		runtime.GOMAXPROCS(8)
	} else {
		runtime.GOMAXPROCS(nrOfThreads)
	}

	array := readFile(filePath)

	result := big.NewInt(1)
	var mutex sync.Mutex
	var wg sync.WaitGroup

	var start int64

	if nrOfThreads == 0 {
		start = time.Now().UnixNano()
		product(array, result)
	} else {
		segments := splitArray(array, nrOfThreads)
		start = time.Now().UnixNano()
		for _, segment := range segments {
			wg.Add(1)
			go partialProduct(segment, result, &mutex, &wg)
		}

		wg.Wait()
	}
	end := time.Now().UnixNano()
	fmt.Printf("Vreme izvrsenja %d ns\n", (end - start))
}
