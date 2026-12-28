package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {

	content := " Hello, World! "

	file, err := os.Create("./test.txt")

	// if err != nil {
	// 	// panic is used to handle errors in Go. It stops the normal execution of the program and prints the error message.
	// 	panic(err)
	// }
	checkNilError(err)

	length, err := io.WriteString(file, content)

	// if err != nil {
	// 	panic(err)
	// }
	checkNilError(err)

	fmt.Println("Length is: ", length)

	defer file.Close()

	readFile("./test.txt")

}


func readFile(fileName string) {
	databyte, err := ioutil.ReadFile(fileName)

	// if err != nil {
	// 	panic(err)
	// }
	checkNilError(err)

	fmt.Println("Text data inside the file is: ", databyte)
	fmt.Println("Text data inside the file is: ", string(databyte))
}

func checkNilError(err error) {
	if err != nil {
		panic(err)
	}
}