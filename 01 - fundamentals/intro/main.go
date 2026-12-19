
// Defines that this code belongs to the main package
package main

// Imports the formatting package. "format" after import is the alias used to reference this package.
import format "fmt"

// Variable declarations
var name string = "Jean" // string
var age int = 18 // int
var height float64 = 1.66 // float
var isAdult bool = true // boolean

/* Note: the numbers 64, 32, 16, and 8 refer to the number of bits a variable can occupy. */

// Functions
func sayName(name string) { // The parameter type must be declared.
    format.Printf("Hi, my name is %s\n", name)
}
// Note: %s indicates where the parameter will be inserted, in this case, a string.

func sayAge(age int) {
    format.Printf("I'm %d years old \n", age)
}
// Note: %d indicates where the parameter will be inserted, in this case, an integer.

// Main function
func main() {
    sayName(name)
    sayAge(age)
}
// The main function is the entry point of the program. It is executed first, regardless of the order in which functions are declared.