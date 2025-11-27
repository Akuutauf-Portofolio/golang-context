package main

import (
	"context"
	"fmt"
	"testing"
)

// context
// merupakan sebuah data yang digunakan untuk membawa value, dan sinyal (cancel, timeout, deadline)
// context biasanya dibuat per request (seperti request masuk ke server web http)
// context digunakan untuk mempermudah kita dalam meneruskan value dan sinyal antar proses
// jikalau context meneruskan sinyal pembatalan ke proses lain, maka semua proses otomatis akan dibatalkan
// hampir semua hal memanfaatkan context, seperti: database, http server, http client dll
// bahkan pada google, ketika menggunakan golang context wajib digunakan dan selalu dikirim ke setiap function yang dikirim
// context terdapat di package context, dan direpresentasikan dalam bentuk interface Context
// context.Background() : digunakan untuk membuat context kosong, yang nantinya difungsikan untuk main, unit text, atau request
// context.TODO() : sama seperti context.Background(), namun masih belum jelas context ini digunakan untuk apa nantinya

func TestContext(t *testing.T) {
	// membuat variabel untuk menyimpan context dalam 2 cara
	background := context.Background() // cara 1
	fmt.Println(background)
	
	todo := context.TODO() // cara2
	fmt.Println(todo)
}
