package main

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

// context with cancel
// sinyal cancel pada context dibutuhkan biasanya pada saat butuh menjalankan proses lain,-
// dan kita ingin memberikan sinyal cancel ke proses tersebut
// biasanya proses ini berupa goroutine yang berbeda, sehingga dengan mudah jika kita ingin-
// membatalkan eksekusi goroutine
// namun goroutine harus diberikan pengecekan terhadap context
// context.WithCancel(parent) : digunakan untuk membuat context dengan signal cancel
// goroutine leak : adalah proses goroutine yang jalan terus, tidak pernah berhenti dan tidak bisa dihentikan
// proses goroutine yang leak akan sangat berbahaya jika jalan terus diluar penggunaan yang semestinya,-
// yang mengakibatkan web kita jadi lambat dan konsumsi memorinya juga tinggi (bisa ditangani salah satunya dengan signal cancel di context)
// context cancel bisa dimanfaatkan untuk request web maupun database, semisal terjadi error atau penangan lain, bisa jaga jaga dengan-
// pencegahan query yang berkelanjutan dengan context cancel

// membuat function yang memicu gorotine leak (perulangan yang tidak berhenti meski program sudah selesai)
// solusi baru gunakan context yang ditambahkan melalui parameter
// context akan mengecek, apakah sudah dibatalkan atau belum, kalau sudah, maka perulangan tanpa ujung akan di batalkan
func CreateCounter(ctx context.Context) chan int {
	// membuat channel
	destination := make(chan int)

	// membuat goroutine dengan anonymous function
	go func ()  {
		// melakukan defer ketika channel sudah selesai 
		defer close(destination)

		// membuat counter
		counter := 1

		// membuat perulangan tanpa stop
		for {
			select {
				case <- ctx.Done(): // kalau perulangannya sudah selesai, maka done atau batalkan (perulangan di sisi penggunaan function)
					return // gunakan return untuk keluar dari goroutine, perulangan dan close channel, kalau break hanya keluar dari perulangan saja
				default: // kalau belum selesai lakukan increment, hingga batas maksimal penggunaan create di bawah selesai
					destination <- counter
					counter++
			}
		}
	} ()

	// mengembalikan retun isi channel
	return destination
}

// membuat pengujian
func TestContextWithCancel(t *testing.T) {
	// menampilkan jumlah goroutine sebelum proses dijalankan (normal nya adalah 2)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	// membuat context parent dan context child dengan cancel
	parent := context.Background()
	ctx, cancel := context.WithCancel(parent) // function with cancel mengembalikan 2 return (context, dan function cancel)

	// mebuat variabel untuk menyimpan isi / hasil channel dari function CreateCounter
	destination := CreateCounter(ctx)

	// pada saat proses counter berjalan seharusnya jumlah goroutinnya adalah 3
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	// melakukan perulangan untuk memberhentikan program
	for n := range destination { // perulangan sesuai jumlah data destination dengan range
		// menampilkan counter sekarang
		fmt.Println("Counter", n)

		// melakukan stop perulangan ketika sudah mencapai iterasi 10
		if n == 10 {
			break
		}
	}

	// kalau perulangan sudah selesai, maka bisa lakukan kirim sinyal cancel ke context
	// agar perulangan yang tanpa akhir di function CreateCounter bisa selesai atau done
	cancel()

	// kasih timer karena kecepetan untuk memuncul program setelah kirim sinyal cancel
	time.Sleep(2 * time.Second)
	
	// menampilkan jumlah goroutine setelah proses (normalnya adalah 2, namun di sini 3 ada kejanggalan)
	// dimana proses pada function CreateCounter setelah dijalankan dan program selesai, namun goroutine masih berjalan (leak)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())
}