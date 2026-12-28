package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

func main(){

	PerformGetRequest()

	PerformPostJsonRequest()

	PerformPostFormRequest()

}

func PerformGetRequest(){
	const myURL = "http://localhost:8000/get"

	response, err := http.Get(myURL)

	if err!=nil {
		panic(err)
	}

	defer response.Body.Close()

	fmt.Println("Status code: ", response.StatusCode)
	fmt.Println("Content length is: ", response.ContentLength)

	var responseString strings.Builder
	content, _ := ioutil.ReadAll(response.Body)
	byteCount, _ := responseString.Write(content)

	fmt.Println("ByteCount is: ", byteCount)
	fmt.Println(responseString.String())

	// fmt.Println(string(content))
}


func PerformPostJsonRequest(){
	const myURL = "http://localhost:8000/post"

	// fake json payload
	
	requestBody := strings.NewReader(`
		{
			"coursename" : "Golang",
			"price" : 0,
		}
	`)

	response, err := http.Post(myURL, "application/json", requestBody)
	
	if err!=nil {
		panic(err)
	}

	defer response.Body.Close()

	content, _ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))

}


func PerformPostFormRequest(){
	const myURL = "http://localhost:8000/postform"

	data := url.Values{}
	data.Add("firstname", "Mihir")
	data.Add("lastname", "Khunt")

	response, err := http.PostForm(myURL, data)

	if err!=nil {
		panic(err)
	}

	defer response.Body.Close()

	content, _ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))

}