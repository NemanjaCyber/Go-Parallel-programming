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

func multiply(matrix1 [][]int, matrix2 [][]int) [][]int {
	n1 := len(matrix1)
	n2 := len(matrix2)
	result := make([][]int, n1)
	for i := range result {
		result[i] = make([]int, n2)
	}
	for i := 0; i < n1; i++ {
		for k := 0; k < n2; k++ {
			pom := matrix1[i][k]
			for j := 0; j < n2; j++ {
				result[i][j] += pom * matrix2[k][j]
			}
		}
	}
	return result
}

func splitMatrix(matrix [][]int, nrOfThreads int) (subMatrices [][][]int) {
	splitter := len(matrix) / nrOfThreads
	for i := 0; i < nrOfThreads; i++ {
		subMatrices = append(subMatrices, matrix[splitter*i:(splitter*(i+1))])
	}
	return
}

func parallelMultiply(result *[][][]int, matrix1 [][]int, matrix2 [][]int, i int) {
	(*result)[i] = multiply(matrix1, matrix2)
}

func readFile(filePath string) (matrix1 [][]int, matrix2 [][]int) {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var temp []int
	matrixNr := 1
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		words := strings.Fields(scanner.Text())
		if len(words) != 0 {
			for _, element := range words {
				i, err := strconv.Atoi(element)
				if err != nil {
					log.Fatal(err)
				}
				temp = append(temp, i)
			}
			if matrixNr == 1 {
				matrix1 = append(matrix1, temp)
			} else {
				matrix2 = append(matrix2, temp)
			}
			temp = nil
		} else {
			matrixNr = 2
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return
}

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: go run main.go <filePath> <nrOfThreads>")
	}

	filePath := os.Args[1]
	nrOfThreads, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal("Invalid number of threads")
	}

	if nrOfThreads <= 0 {
		runtime.GOMAXPROCS(1)
	} else if nrOfThreads >= 16 {
		runtime.GOMAXPROCS(8)
	} else {
		runtime.GOMAXPROCS(nrOfThreads)
	}

	matrix1, matrix2 := readFile(filePath)

	resultMatrix := make([][][]int, nrOfThreads)

	var wg sync.WaitGroup

	var start int64

	if nrOfThreads == 0 {
		start = time.Now().UnixNano()
		_ = multiply(matrix1, matrix2)
		end := time.Now().UnixNano()
		fmt.Printf("Vreme izvrsenja %d ns\n", (end - start))
	} else {
		subMatrices := splitMatrix(matrix1, nrOfThreads)
		start = time.Now().UnixNano()
		for i := 0; i < nrOfThreads; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				parallelMultiply(&resultMatrix, subMatrices[index], matrix2, index)
			}(i)
		}
		wg.Wait()

		end := time.Now().UnixNano()
		fmt.Printf("Vreme izvrsenja %d ns\n", (end - start))
	}
}
