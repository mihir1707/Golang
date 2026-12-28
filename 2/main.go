package main

import (
	"fmt"
)

func main() {

	// ----- Methods -----

	// user := User{"Mihir", "mihir@gmail.com", true, 25}
	// fmt.Println(user)
	// user.GetStatus()
	// user.NewEmail()
	// fmt.Println("Email of this user is: ", user.Email) // Email will not change because we are using value receiver





	// ----- Defer -----

	// defer fmt.Println("World") // execute at last because defer is used
	// fmt.Println("Hello")

	
	// defer - LIFO (Last In First Out) - execute at last
	
	defer fmt.Println("One")
	defer fmt.Println("Two")
	// myDefer()
	defer fmt.Println("Three")
	fmt.Println("Hello")
	myDefer()
}


func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i) // will print 4,3,2,1,0 because defer is used
	}
}


// type User struct {
// 	Name string
// 	Email string
// 	Status bool
// 	Age  int
// }

// // method
// func (u User) GetStatus() {
// 	fmt.Println("Is user active: ", u.Status)
// }

// func (u User) NewEmail() {
// 	u.Email = "test@gmail.com"
// 	fmt.Println("Email of this user is: ", u.Email)
// }