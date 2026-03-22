// package main

// import (
// 	"fmt"
// 	"io"
// 	"os"
// )

// func redfile(filename string) (string, error) {
// 	fil, err := os.Open(filename)
// 	if err != nil {
// 		j := "Error"
// 		return j, err
// 	}
// 	defer fil.Close()
// 	j, err := fil.Stat()
// 	if err != nil {
// 		j := "Error"
// 		return j, err
// 	}
// 	siz := j.Size()
// 	buffer := make([]byte, siz)
// 	_, err = io.ReadFull(fil, buffer)
// 	// for i := 0; i < len(buffer); i++ {
// 	return string(buffer), nil
// 	// }
// }
// func main() {
// 	j, err := redfile("makefile")
// 	if err != nil {
// 		fmt.Println("Error", err)
// 	}
// 	fmt.Println(j)
// }

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func readfile(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "error", err
	}
	defer file.Close()
	var result []byte
	reader := bufio.NewReader(file)
	for {
		chunk := make([]byte, 1024)
		n, err := reader.Read(chunk)
		if n > 0 {
			result = append(result, chunk[:n]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "Error", err
		}
	}
	return string(result), nil
}

func main() {
	j, err := readfile("makefile")
	if err != nil {
		fmt.Println("Error", err)
	}
	fmt.Println(j)
}
