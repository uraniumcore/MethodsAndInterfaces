package main

import (
	"cmp"
	"fmt"
)

// Methods vs. Functions

// add Function
func add(a, b int) int {
	return a + b
}

// User Method
type User struct {
	Name string
}

func (u User) Greet() {
	fmt.Println("Hello,", u.Name)
}

// Value Receiver vs Pointer Receiver

// Counter struct
type Counter struct {
	Value int
}

// IncrementV value receiver
func (c Counter) IncrementV() {
	c.Value++
}

// IncrementP pointer receiver
func (c *Counter) IncrementP() {
	c.Value++
}

func main() {
	// Methods vs. Functions

	// Function
	result := add(2, 3)
	fmt.Println(result) // 5

	// Method
	user := User{Name: "Alice"}
	user.Greet()

	// Value Receiver vs Pointer Receiver

	// Value Receiver
	counterV := Counter{Value: 0}
	counterV.IncrementV()

	// Pointer Receiver
	counterP := Counter{Value: 0}
	counterP.IncrementP()

	fmt.Println(counterV.Value, counterP.Value) // 0 1

	// Go's Automatic Dereferencing
	// Go makes pointer receiver methods convenient.

	c := Counter{}
	c.IncrementP()

	// Even though [ func (c *Counter) Increment() ] expects a pointer,
	// Go automatically does: [ (&c).Increment() ] behind the scenes.

	// Similarly:
	//
	// p := &Counter{}
	// p.Increment()
	//
	// works for value receiver methods too.

	// When to Use Pointer Receivers
	// 1. Need to modify the struct
	/*
		func (u *User) SetName(name string) {
		    u.Name = name
		}
	*/

	// 2. The struct is large
	/*
		type BigStruct struct {
		    Data [10000]int
		}
	*/
	// Copying this on every method call is expensive.
	/*
		func (b *BigStruct) Process() {}
	*/

	// 3. Consistency
	// If one method uses a pointer receiver, most methods on that type should also use pointer receivers.

	// Methods on Non-Struct Types
	// Methods are not limited to structs.
	/*
		type Celsius float64

		func (c Celsius) ToFahrenheit() float64 {
		    return float64(c)*9/5 + 32
		}

		temp := Celsius(25)
		fmt.Println(temp.ToFahrenheit())
	*/

	// Methods and Interfaces
	// Methods are what allow types to satisfy interfaces.
	// Example:
	/*
		type Speaker interface {
		    Speak()
		}
		type Dog struct{}

		func (d Dog) Speak() {
		    fmt.Println("Woof")
		}
	*/

	// Dog automatically implements Speaker.

	/*
		var s Speaker = Dog{}

		s.Speak()
	*/

	// Generics

	// 1. Type Inference
	nums := []int{1, 2, 3}

	// Explicit call (passing the type 'int')
	PrintSlice[int](nums)

	// Inferred call (the compiler sees 'nums' is []int, so T must be int)
	PrintSlice(nums)

	// 2. Type Constraints

}

// Generics

// 1. Type Inference

func PrintSlice[T any](s []T) {
	for _, v := range s {
		fmt.Println(v)
	}
}

// 2. Type Constraints

// Number Custom constraint allowing only int and float64
type Number interface {
	int | float64
}

// Add T is constrained by the Number interface
func Add[T Number](a, b T) T {
	return a + b
}

// Find Built-in constraint: 'comparable' (allows == and != operations)
func Find[T comparable](slice []T, target T) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

// 3. Generic Types / Interfaces

// A generic struct

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() T {
	if len(s.items) == 0 {
		var zero T // Returns the zero value of type T (e.g., 0 for int, "" for string)
		return zero
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last
}

// 4. Generic Functions

// T is constrained to ordered types (numbers, strings) so we can use < and >

func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// 5. Why Generics?
// Solves two problems: the same function for different types, relying on interface{} runtime type assertions
// 1. Reusability; 2. Compile-Time Type Safety; 3. Performance
