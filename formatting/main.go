package main

import "fmt"

type Point struct {
	x int
	y int
}

func main() {
	fmt.Println("1. General")
	p := Point{1, 2}
	fmt.Printf("%v\n", p)  // defalut
	fmt.Printf("%+v\n", p) // with field name
	fmt.Printf("%#v\n", p) // Go-syntax representation, the value written the way you would type it in Go source code
	fmt.Printf("%T\n", p)  // type
	fmt.Println()

	fmt.Println("2. Integers")
	i := 42
	fmt.Printf("%v\n", i) // default
	fmt.Printf("%d\n", i) // default
	fmt.Printf("%b\n", i) // binary
	fmt.Printf("%o\n", i) // octal (base-8)
	fmt.Printf("%O\n", i) // octal with 0o prefix
	fmt.Printf("%x\n", i) // hex, lower (base-16)
	fmt.Printf("%X\n", i) // hex, upper (base-16)
	fmt.Printf("%c\n", i) // the char of that code point
	fmt.Printf("%U\n", i) // Unicode format

	fmt.Println("3. Floats")
	f := 3.14159
	fmt.Printf("%v\n", f)   // default, same as %g
	fmt.Printf("%g\n", f)   // shortest form that keeps precision (%e or %f)
	fmt.Printf("%f\n", f)   // decimal, no exponent (6 places by default)
	fmt.Printf("%.2f\n", f) // 2 decimal places
	fmt.Printf("%e\n", f)   // scientific notation, lower
	fmt.Printf("%E\n", f)   // scientific notation, upper
	fmt.Println()

	bf := 123456789.0
	fmt.Printf("%v\n", bf)   // default, same as %g
	fmt.Printf("%g\n", bf)   // shortest form that keeps precision (%e or %f)
	fmt.Printf("%f\n", bf)   // decimal, no exponent (6 places by default)
	fmt.Printf("%.2f\n", bf) // 2 decimal places
	// noticed that %e is not equal to %g
	fmt.Printf("%e\n", bf) // scientific notation, lower
	fmt.Printf("%E\n", bf) // scientific notation, upper
	fmt.Println()

	sf := 0.00000000123
	fmt.Printf("%v\n", sf)   // default, same as %g
	fmt.Printf("%g\n", sf)   // shortest form that keeps precision (%e or %f)
	fmt.Printf("%f\n", sf)   // decimal, no exponent (6 places by default)
	fmt.Printf("%.2f\n", sf) // 2 decimal places
	// noticed that %e is not equal to %g
	fmt.Printf("%e\n", sf) // scientific notation, lower
	fmt.Printf("%E\n", sf) // scientific notation, upper
	fmt.Println()

	fmt.Println("4. Strings")
	s := "hello world"
	fmt.Printf("%v\n", s)  // default
	fmt.Printf("%s\n", s)  // default
	fmt.Printf("%q\n", s)  // double-quoted, escaped
	fmt.Printf("%x\n", s)  // hex of each byte
	fmt.Printf("% x\n", s) // hex with spaces between bytes
	fmt.Println()

	fmt.Println("5. Booleans")
	b := true
	fmt.Printf("%v\n", b)
	fmt.Printf("%t\n", b)
	fmt.Println()

	fmt.Println("6. Pointers")
	addr := &p
	fmt.Printf("%v\n", addr)
	fmt.Printf("%p\n", addr)
	fmt.Println()
}
