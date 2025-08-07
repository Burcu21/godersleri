package main

import "fmt"

func main() {
	var a int = 30
	b := "burcu"
	c := 3.14
	d := true

	fmt.Printf("a'nin veri tipi : %T\nb'nin veri tipi : %T\nc'nin veri tipi : %T\nd'nin veri tipi : %T\n", a, b, c, d)

	/* uint8       the set of all unsigned  8-bit integers (0 to 255)
	   uint16      the set of all unsigned 16-bit integers (0 to 65535)
	   uint32      the set of all unsigned 32-bit integers (0 to 4294967295)
	   uint64      the set of all unsigned 64-bit integers (0 to 18446744073709551615)

	   int8        the set of all signed  8-bit integers (-128 to 127)
	   int16       the set of all signed 16-bit integers (-32768 to 32767)
	   int32       the set of all signed 32-bit integers (-2147483648 to 2147483647)
	   int64       the set of all signed 64-bit integers (-9223372036854775808 to 9223372036854775807)

	   float32     the set of all IEEE 754 32-bit floating-point numbers
	   float64     the set of all IEEE 754 64-bit floating-point numbers

	   complex64   the set of all complex numbers with float32 real and imaginary parts
	   complex128  the set of all complex numbers with float64 real and imaginary parts

	   byte        alias for uint8
	   rune        alias for int32
	*/
	/* // invalid array types
	   type (
	   	T1 [10]T1                 // element type of T1 is T1
	   	T2 [10]struct{ f T2 }     // T2 contains T2 as component of a struct
	   	T3 [10]T4                 // T3 contains T3 as component of a struct in T4
	   	T4 struct{ f T3 }         // T4 contains T4 as component of array T3 in a struct
	   )

	   // valid array types
	   type (
	   	T5 [10]*T5                // T5 contains T5 as component of a pointer
	   	T6 [10]func() T6          // T6 contains T6 as component of a function type
	   	T7 [10]struct{ f []T7 }   // T7 contains T7 as component of a slice in a struct
	   ) */
}
