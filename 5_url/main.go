package main

import (
	"fmt"
	"net/url"
)

const myUrl string = "https://www.youtube.com/watch?v=cl7_ouTMFh0&list=PLRAV69dS1uWQGDQoBYMZWKjzuhCaOnBpa&index=26"

func main(){

	// fmt.Println(myUrl)

	// parsing
	result, _ := url.Parse(myUrl)

	// fmt.Println(result)
	// fmt.Println(result.Scheme) // https
	// fmt.Println(result.Host) // www.youtube.com
	// fmt.Println(result.Path) // /watch
	// fmt.Println(result.Port())
	// fmt.Println(result.RawQuery) // v=cl7_ouTMFh0&list=PLRAV69dS1uWQGDQoBYMZWKjzuhCaOnBpa&index=26

	qparams := result.Query()
	fmt.Printf("The type of query params are : %T\n", qparams)
	fmt.Println(qparams)



	// Constructing a new URL

	// https://codeforces.com/profile/_Infinity_Leo_
	partsOfURL := &url.URL{
		Scheme: "https",
		Host: "codeforces.com",
		Path: "/profile/_Infinity_Leo_",
		// RawPath: ,
	}

	anotherURL := partsOfURL.String()

	fmt.Println(anotherURL)

}