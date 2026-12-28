package main

import (
	"encoding/json"
	"fmt"
)


type course struct {
	Name string `json:"coursename"`
	Price int
	Platform string `json:"website"`
	Password string `json:"-"` // remove password from json
	Tags []string `json:"tags,omitempty"` // omitempty - if Tags null do not print
}

func main(){

	// EncodeJson()

	DecodeJson()

}


func EncodeJson(){

	Courses := []course{
		{
			"ReactJS",
			299,
			"LearnCode.com",
			"abc123",
			[]string{"web-dev", "js"},
		},
		{
			"MERN",
			199,
			"LearnCode.com",
			"xyz123",
			[]string{"full-stack", "js"},
		},
		{
			"AI",
			599,
			"LearnCode.com",
			"mno123",
			nil,
		},
	}


	// package this data as json data

	// finalJson, err := json.Marshal(Courses)
	finalJson, err := json.MarshalIndent(Courses, "", "\t")

	if err!=nil {
		panic(err)
	}

	fmt.Printf("%s\n", finalJson)

}


func DecodeJson(){
	jsonData := []byte(`
		{
			"coursename": "ReactJS",
			"Price": 299,
			"website": "LearnCode.com",
			"tags": ["web-dev", "js"]
		}
	`)

	var Course course

	checkValid := json.Valid(jsonData)

	if checkValid {
		fmt.Println("JSON was valid")
		json.Unmarshal(jsonData, &Course)
		fmt.Printf("%#v\n", Course)
	} else {
		fmt.Println("JSON WAS NOT VALID")
	}


	// some cases where you just want to add data to key value

	var myOnlineData map[string]interface{}

	json.Unmarshal(jsonData, &myOnlineData)
	fmt.Printf("%#v\n", myOnlineData)

	for k,v := range myOnlineData {
		fmt.Printf("Key is %v and value is %v and Type is: %T\n", k, v, v)
	}

}