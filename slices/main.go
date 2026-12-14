package main

import "fmt"

func main() {
	s1 := make([]int, 1)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s1), cap(s1), s1)

	modSlice(s1)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s1), cap(s1), s1)

	// the internal array change as cap is not enough
	appendSlice(s1)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s1), cap(s1), s1)
	fmt.Println()

	// the internal arrage is not change as cap is enough
	s2 := make([]int, 1, 10)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s2), cap(s2), s2)
	appendSlice(s2)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s2), cap(s2), s2)
	fmt.Println()

	// conclusion: we should not reply on cap size but return the new slice if function might change the slice cap
	// caller who see the function with slice return will also know that this function might change the slice cap
	s3 := make([]int, 1)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s3), cap(s3), s3)
	s3 = betterAppendSlice(s3)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s3), cap(s3), s3)

	s3 = make([]int, 1, 10)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s3), cap(s3), s3)
	s3 = betterAppendSlice(s3)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s3), cap(s3), s3)
	fmt.Println()

	// it also work if we pass by pointer
	// for caller usage will be a bit different
	// one benifit is caller now can NOT 'forget' to replace
	// appendSliceByPointer(&betterAppendSlice(s3)) // compile error
	// appendSliceByPointer(&s3[2:4])               // compile error
	s4 := make([]int, 1)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s4), cap(s4), s4)
	appendSliceByPointer(&s4)
	fmt.Printf("len=%d cap=%d val=%v\n", len(s4), cap(s4), s4)
	fmt.Println()
}

// the caller sees this change
func modSlice(s []int) { s[0] = 99 }

// the caller does NOT see this
func appendSlice(s []int) {
	s = append(s, 1)
	s[0] = 98
}

func betterAppendSlice(s []int) []int {
	s = append(s, 1)
	s[0] = 98
	return s
}

// inside the function:
// 1. It's noisier: you need *s everywhere
// 2. and indexing needs parentheses, (*s)[0], because *s[0] parses as *(s[0]).
func appendSliceByPointer(s *[]int) {
	*s = append(*s, 1)
	(*s)[0] = 98
}
