package main

import (
	"bufio"
	"fmt"
	"log"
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

func main() {

	filePath := os.Args[1]
	nrOfThreads, _ := strconv.Atoi(os.Args[2])

	//debug.SetGCPercent(-1)

	if nrOfThreads <= 0 {
		runtime.GOMAXPROCS(1)
	} else if nrOfThreads >= 16 {
		runtime.GOMAXPROCS(8)
	} else {
		runtime.GOMAXPROCS(nrOfThreads)
	}

	arr := readFile(filePath)

	n := len(arr)

	var start int64

	if nrOfThreads == 0 {
		start = time.Now().UnixNano()

		for phase := 0; phase < n; phase++ {
			for i := phase % 2; i < n-1; i += 2 {
				if arr[i] > arr[i+1] {
					arr[i], arr[i+1] = arr[i+1], arr[i]
				}
			}
		}

		end := time.Now().UnixNano()
		fmt.Printf("Vreme izvrsenja %d ns\n", (end - start))

		//fmt.Print("Prva 20 el:", arr[:20], "\n")
		//runtime.GC()
	} else {
		var wg sync.WaitGroup

		start = time.Now().UnixNano()

		for phase := 0; phase < n; phase++ {
			wg.Add(nrOfThreads)

			for t := 0; t < nrOfThreads; t++ {
				go func(threadId, currentPhase int) {
					defer wg.Done()

					start := threadId * (n / nrOfThreads)
					end := start + (n / nrOfThreads)
					if threadId == nrOfThreads-1 {
						end = n - 1
					}

					for i := start + (currentPhase % 2); i < end; i += 2 {
						if i+1 < n && arr[i] > arr[i+1] {
							arr[i], arr[i+1] = arr[i+1], arr[i]
						}
					}
				}(t, phase)
			}

			wg.Wait()
		}

		end := time.Now().UnixNano()
		fmt.Printf("Vreme izvrsenja %d ns\n", (end - start))

		//fmt.Print("Prva 20 el:", arr[:20], "\n")
		//runtime.GC()
	}
}
