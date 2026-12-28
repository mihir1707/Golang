package main

// const ct int = 5

func main() {

	// var username string = "mihir"
	// fmt.Println(username)
	// fmt.Printf("Variable type : %T \n\n", username)

	// var isCorrect bool = true
	// fmt.Println(isCorrect)
	// fmt.Printf("Variable type : %T \n\n", isCorrect)

	// var smallVal uint8 = 255
	// // var smallVal uint8 = 256 // error
	// fmt.Println(smallVal)
	// fmt.Printf("Variable type : %T \n\n", smallVal)

	// uint8 - [0 to 255]
	// uint16 - [0 to 65535]

	// int8 - [-128 to 127]
	// int16 - [-32768 to 32767]

	// var smallFloat float32 = 255.45553434354543456754565545
	// // var smallFloat float64 = 255.45553434354543456754565545
	// fmt.Println(smallFloat)
	// fmt.Printf("Variable type : %T \n\n", smallFloat)

	// ---------- default values and some aliases ----------

	// var x int
	// // var x string
	// // var x bool
	// // var x float64
	// fmt.Println(x)
	// fmt.Printf("Variable type : %T \n\n", x)

	// ---------- implicit type ----------

	// var tm = "abcd"
	// fmt.Println(tm)
	// // tm = 5 // error

	// no var style

	// y := 45 // only allow to inside methods or functions do not assign this way in global
	// fmt.Println(y)

	// walrus operator -> :=

	// ---------- user input ----------

	// reader := bufio.NewReader(os.Stdin)
	// fmt.Print("Enter Input: ")

	// // comma ok, comma error syntax
	// // input, error
	// input, _ := reader.ReadString('\n')
	// fmt.Println("You entered: ", input)

	// ---------- conversion ----------

	// fmt.Print("Enter Number : ")
	// reader := bufio.NewReader(os.Stdin)
	// input, _ := reader.ReadString('\n')

	// fmt.Println("You entered: ", input)

	// // newNum, err := strconv.ParseFloat(input, 64)
	// // Error:  strconv.ParseFloat: parsing "44\n": invalid syntax

	// newNum, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// } else {
	// 	fmt.Println("Converted Number: ", newNum + 1)
	// }

	// ---------- time ----------

	// currentTime := time.Now()
	// fmt.Println(currentTime)
	// fmt.Println(currentTime.Format("01-02-2006"))
	// fmt.Println(currentTime.Format("01-02-2006 15:04:05 Monday"))

	// ---------- Pointers ----------

	// var ptr *int
	// fmt.Println("Value of pointer: ", ptr);

	// myNumber := 45
	// var ptr = &myNumber
	// fmt.Println("Value of pointer: ", ptr);
	// fmt.Println("Value of pointer: ", *ptr);

	// *ptr = *ptr + 2
	// fmt.Println("Value of myNumber: ", myNumber);

	// ---------- Arrays ----------

	// var fruits [5]string
	// fruits[0] = "Apple"
	// // fruits[1] = "Mango"
	// fruits[2] = "Banana"
	// fruits[3] = "Grapes"
	// // fruits[4] = "Orange"

	// fmt.Println("Fruits: ", fruits)
	// fmt.Println("Length of Fruits: ", len(fruits))

	// var veg = [5]string{"Potato", "Tomato", "Brinjal"}
	// fmt.Println("Veg: ", veg)
	// fmt.Println("Length of Veg: ", len(veg))

	// --------- Slices ----------

	// var fruits = []string{"Banana"}
	// fmt.Printf("Type of fruits : %T\n", fruits)

	// fruits = append(fruits, "Mango", "Apple")
	// fmt.Println("Fruits: ", fruits)

	// // fruits = append(fruits[1:2])
	// fruits = append(fruits[:2])
	// fmt.Println("Fruits: ", fruits)

	// highScores := make([]int, 4)
	// highScores[0] = 45
	// highScores[1] = 18
	// highScores[2] = 33
	// highScores[3] = 93
	// // highScores[4] = 1

	// highScores = append(highScores, 1, 7)

	// fmt.Println("High Scores: ", highScores)
	// fmt.Println("Is Sorted: ", sort.IntsAreSorted(highScores))

	// sort.Ints(highScores)

	// fmt.Println("High Scores: ", highScores)
	// fmt.Println("Is Sorted: ", sort.IntsAreSorted(highScores))

	// how to remove a value from slice based on index

	// var courses = []string{"NodeJS", "JavaScript", "ReactJS", "Python", "GoLang"}
	// fmt.Println("Courses: ", courses)

	// var index int = 2
	// courses = append(courses[:index], courses[index+1:]...)
	// fmt.Println("Courses: ", courses)

	// ---------- Maps ----------

	// languages := make(map[string]string)
	// languages["JS"] = "JavaScript"
	// languages["PY"] = "Python"
	// languages["GO"] = "GoLang"

	// fmt.Println("Languages: ", languages)
	// fmt.Println("Length of Languages: ", len(languages))
	// fmt.Println("JS shorts for: ", languages["JS"])

	// delete(languages, "JS")
	// fmt.Println("Languages: ", languages)

	// for key, value := range languages {
	// 	fmt.Printf("For Key %v, Value is %v\n", key, value)
	// }

	// for _, value := range languages {
	// 	fmt.Printf("For Key v, Value is %v\n", value)
	// }

	// ---------- structs ----------

	// - no inheritance in golang
	// - no super or parent class in golang

	// mihir := User{"Mihir", "mihirkhunt@gmail.com", true, 21}
	// fmt.Println(mihir)
	// fmt.Printf("User Details: %+v\n", mihir)
	// fmt.Printf("User Name: %v\n", mihir.Name)

	// ---------- if-else ----------

	// loginCount := 45
	// var result string

	// if loginCount < 10 {
	// 	result = "Regular User"
	// } else if loginCount < 20 {
	// 	result = "Power User"
	// } else {
	// 	result = "Super User"
	// }

	// fmt.Println(result)

	// if 9%2 == 0 {
	// 	fmt.Printf("number is even\n")
	// } else {
	// 	fmt.Printf("number is odd\n")
	// }

	// if num := 10; num <10 {
	// 	fmt.Println("number is less than 10")
	// } else {
	// 	fmt.Println("number is greater or equal to 10")
	// }

	// if err != nil {

	// }

	// ---------- switch-case ----------

	// rand.Seed(time.Now().UnixNano())
	// // generate a random number between 1 and 6
	// diceNumber := rand.Intn(6) + 1
	// fmt.Println("Dice Number: ", diceNumber)

	// switch diceNumber {
	// case 1:
	// 	fmt.Println("You got a 1")
	// case 2:
	// 	fmt.Println("You got a 2")
	// case 3:
	// 	fmt.Println("You got a 3")
	// 	fallthrough // fallthrough will execute the next case even if it does not match
	// case 4:
	// 	fmt.Println("You got a 4")
	// case 5:
	// 	fmt.Println("You got a 5")
	// case 6:
	// 	fmt.Println("You got a 6")
	// default:
	// 	fmt.Println("Invalid Dice Number")
	// }





	// ---------- loops ----------

	// days := []string{"Sunday", "Wednesday", "Friday", "Saturday"}
	// fmt.Println(days)

	// for d:=0; d<len(days); d++ {
	// 	fmt.Println(days[d])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	// for index, day := range days {
	// 	fmt.Printf("Index: %v, Day: %v\n", index, day)
	// }


	// rougueValue := 1
	// for rougueValue < 10 {

	// 	if rougueValue == 2 {
	// 		goto lco
	// 	}

	// 	if rougueValue == 5 {
	// 		// break

	// 		rougueValue++
	// 		continue
	// 	}

	// 	fmt.Println("Value is ", rougueValue)
	// 	rougueValue++
	// }

	// //  go to | lco is label name use other name also
	// lco:
	// 	fmt.Println("Jumping at GoLang")





	// ---------- functions ----------

	// greeter()

	// result := adder(3, 5)
	// fmt.Println("Result is: ", result)

	// // proResult := proAdder(3, 5, 6, 7, 8, 9)
	// proResult := proAdder(3, 5)
	// fmt.Println("Pro Result is: ", proResult)

	// num1, str1 := f()
	// fmt.Println("Num1 is: ", num1)
	// fmt.Println("Str1 is: ", str1)


}

// type User struct {
// 	Name   string
// 	Email  string
// 	Status bool
// 	Age    int
// }


// func greeter() {
// 	fmt.Println("Hello World")
// }

// func adder(num1 int, num2 int) int {
// 	return num1 + num2
// }

// func proAdder(values ...int) int {
// 	total := 0

// 	for _, value := range values {
// 		total += value
// 	}

// 	return total
// }


// func f() (int, string) {
// 	return 5, "Hello"
// }