package main

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

// context with deadline
// context deadline implementasinya hampir sama, namun yang membedakan adalah-
// kalau timeout menggunakan rentang waktu kedepannya, sedangkan deadline megunakan konsep waktu terjadwal
// seperti contoh : menjalankan function sekarang, dan selesainya (deadline) jam 12.00
// context.WithDeadline(parent, time) : membuat context dengan signal cancel otomatis menggunakan deadline

func CreateCounterWithDeadline(ctx context.Context) chan int {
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
func TestContextWithDeadline(t *testing.T) {
	// menampilkan jumlah goroutine sebelum proses dijalankan (normal nya adalah 2)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	// membuat context parent dan context child dengan deadline
	parent := context.Background()

	// function with deadline mengembalikan 2 return (context, dan function cancel)
	// untuk deadline time nya menggunakan waktu sekaran + 5 detik kedepan sebagai contoh
	ctx, cancel := context.WithDeadline(parent, time.Now().Add(5 * time.Second)) 

	// kalau penggunaan cancel diletakkan di defer (disarankan)
	// meski proses nya cepat, atau deadline tadi dia eksekusi secara otomatis, namun kita masih perlu mendefinisikan cancel
	// cancel untuk jaga jaga, kalau semisal proses nya lewat lebih dari 5 detik, maka otomatis akan di cancel
	// namun kalau lebih cepat dari 5 detik maka kita mau engga mau harus dihentikan/diselesaikan, sehingga tidak menyebabkan leak
	defer cancel()

	// mebuat variabel untuk menyimpan isi / hasil channel dari function CreateCounterWithDeadline
	destination := CreateCounterWithDeadline(ctx)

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
	// dimana proses pada function CreateCounterWithDeadline setelah dijalankan dan program selesai, namun goroutine masih berjalan (leak)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())
}