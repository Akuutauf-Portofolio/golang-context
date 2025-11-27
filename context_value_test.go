package main

import (
	"context"
	"fmt"
	"testing"
)

// context with value
// pada saat awal membuat context, context tidak memiliki value
// kita bisa menambahkan value dengan data pair(key - value) ke dalam context
// saat kita menambahkan value ke dalam context, maka akan tercipta child context baru (original context tidak berubah)
// context.WithValue(parent, key, value) : digunakan untuk menabahkan value ke context (key dan value berjenis interface{}/bebas)

func TestContextWithValue(t *testing.T) {
	// membuat context parent 
	contextA := context.Background()

	// membuat child context dari parent context A
	contextB := context.WithValue(contextA, "b", "B")
	contextC := context.WithValue(contextA, "c", "C")

	// membuat child context dari parent context B
	contextD := context.WithValue(contextB, "d", "D")
	contextE := context.WithValue(contextB, "e", "E")

	// membuat child context dari parent context C
	contextF := context.WithValue(contextC, "f", "F")
	
	// membuat child context dari parent context F
	contextG := context.WithValue(contextF, "g", "G")

	// menampilkan semua isi context
	fmt.Println(contextA)
	fmt.Println(contextB)
	fmt.Println(contextC)
	fmt.Println(contextD)
	fmt.Println(contextE)
	fmt.Println(contextF)
	fmt.Println(contextG)

	// mengambil value dari context menggunakan key
	fmt.Println(contextF.Value("f")) // dapat : mengambil value milik context sendiri bisa
	fmt.Println(contextF.Value("c")) // dapat milik parent : bisa mengambil value milik parent
	fmt.Println(contextF.Value("b")) // tidak dapat : tidak bisa mengambil value milik parent lain
	fmt.Println(contextF.Value("g")) // tidak dapat : tidak bisa mengambil value milik child
}