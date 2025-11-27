package main

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

// context with timeout
// kita bisa mengirimkan sinyal cancel secara otomatis dengan menggunakan pengaturan timeout
// dengan menggunakan pengaturan timeout, kita tidak perlu mengeksekusi cancel secara manual,-
// sinyal cancel akan dikirimkan otomatis apabila waktu timeout sudah terlewati
// penggunaan timeout sangat cocok ketika kita ingin melakukan query database, hit http api,-
// namun dengan batasan maksimal waktu request untuk timeoutnya
// context.WithTimeout(parent, duration) : digunakan untuk membuat context dengan cancel sinyal dan timeout

func CreateCounterWithTimeout(ctx context.Context) chan int {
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
					time.Sleep(1 * time.Second) // simulasi proses yang lama (dengan waktu 1 detik)
			}
		}
	} ()

	// mengembalikan retun isi channel
	return destination
}

// membuat pengujian
func TestContextWithTimeout(t *testing.T) {
	// menampilkan jumlah goroutine sebelum proses dijalankan (normal nya adalah 2)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	// membuat context parent dan context child dengan timeout
	parent := context.Background()
	ctx, cancel := context.WithTimeout(parent, 5 * time.Second) // function with timeout mengembalikan 2 return (context, dan function cancel)

	// kalau penggunaan cancel diletakkan di defer (disarankan)
	// meski proses nya cepat, atau timeout tadi dia eksekusi secara otomatis, namun kita masih perlu mendefinisikan cancel
	// cancel untuk jaga jaga, kalau semisal proses nya lewat lebih dari 5 detik, maka otomatis akan di cancel
	// namun kalau lebih cepat dari 5 detik maka kita mau engga mau harus dihentikan/diselesaikan, sehingga tidak menyebabkan leak
	defer cancel()

	// mebuat variabel untuk menyimpan isi / hasil channel dari function CreateCounterWithTimeout
	destination := CreateCounterWithTimeout(ctx)

	// pada saat proses counter berjalan seharusnya jumlah goroutinnya adalah 3
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	// melakukan perulangan tanpa berhenti juga
	for n := range destination { // perulangan sesuai jumlah data destination dengan range
		// menampilkan counter sekarang
		fmt.Println("Counter", n)
	}

	// kasih timer karena kecepetan untuk memuncul program setelah kirim sinyal cancel
	time.Sleep(2 * time.Second)
	
	// menampilkan jumlah goroutine setelah proses (normalnya adalah 2, namun di sini 3 ada kejanggalan)
	// dimana proses pada function CreateCounterWithTimeout setelah dijalankan dan program selesai, namun goroutine masih berjalan (leak)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())
}