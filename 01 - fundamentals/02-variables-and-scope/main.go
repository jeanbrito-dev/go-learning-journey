package main

import format "fmt"

func variables() {
	// Ways to declare a variable
    var name01 string = "Jean"
    var name02 = "Jean"
    name03 := "Jean" // This way only can be used in functions

	format.Println(name01)
	format.Println(name02)
	format.Println(name03)
}

// Ways to declare a constant
const appName string = "Go Learning Journey"
const (
	projectName string = "Go Learning Journey"
	version = 1.0
	author string = "Jean"
)

// Zero Values in Go
func zeroValues() {
    var name string
    var age int
    var isAdult bool

    format.Println(name)
    format.Println(age)
    format.Println(isAdult)
}

func main() {
    variables()
    zeroValues()

    format.Println(projectName)
    format.Println(version)
    format.Println(author)
}