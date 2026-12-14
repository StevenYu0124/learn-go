package main

import "fmt"

func main() {
	// 1. basic
	fmt.Println("1. basic")
	x := 42
	p := &x
	fmt.Println("x's address &x is ", &x) // &x read as 'address of x'
	fmt.Println("x's value *p is ", *p)   // *p read as 'value at p'
	fmt.Println("")

	// 2. write through pointer
	fmt.Println("2. write through pointer")
	*p = 100 // write through pointer
	fmt.Println(x)
	fmt.Println("")

	// 3. assignment of pointer mist from a real address
	fmt.Println("3. assignment of pointer mist from a real address")
	// p = 50 // cannot use 50 (untyped int constant) as *int value in assignment
	// type of p is *int, which is why we can NOT assign 50 to it here
	// assignment of p must from a real address
	y := 12
	p = &y
	fmt.Println("")

	type User struct {
		Name string
		Age  int
	}

	// 4. The rule: Go is always pass-by-value
	fmt.Println("4. The rule: Go is always pass-by-value")
	a := 10
	b := a
	a = 20
	fmt.Println(a, b)

	// no difference for struct
	u1 := User{"Steven", 30}
	u2 := u1
	u1.Age = 20
	fmt.Println(u1, u2)

	// update of value inside a function does not affect a as it is actually update the copied value, the local variable inside the function
	incrValue(a)
	fmt.Println(a)

	// update through pointer change a
	incrPointer(&a)
	fmt.Println(a)
	fmt.Println("")

	// 5. auto-dereferences
	fmt.Println("5. auto-dereferences")
	u := User{"Steven", 30}
	q := &u

	q.Age = 31 // Go auto-dereferences
	fmt.Println(u)

	(*q).Age = 32
	fmt.Println(u)
	fmt.Println("")

	// 6. common ways to create a struct
	fmt.Println("6. common ways to create a struct")
	p2 := new(User)
	u3 := User{}
	var u4 User
	fmt.Printf("%T\n", u)
	fmt.Printf("%T\n", p2)
	fmt.Printf("%T\n", u3)
	fmt.Printf("%T\n", u4)
	fmt.Println("")

	// 7. empty pointer is nil
	fmt.Println("7. empty pointer is nil")
	var np *User
	fmt.Println(np == nil)
	// fmt.Println(*np) // panic: runtime error: invalid memory address or nil pointer dereference
	fmt.Println("")
}

func incrValue(x int) {
	x++
}

func incrPointer(x *int) {
	*x++
}

func reassign(x *int) {
	a := 100
	x = &a
}
