package main

// parent child context
// context menganut konsep parent and child
// 1 parent context, bisa memiliki banyak child context
// namun 1 child context hanya boleh memiliki 1 parent context
// konsep ini mirip dengan pewarisan/inheritance di pemrograman berbasis object
// parent dan child context akan selalu terhubung dan tidak bisa dilepas
// saat melakukan pembatalan di parent context, maka-
// seluruh child yang memiliki hubungan dengan parent akan dibatalkan
// begitu juga ketika menyisipkan data di context A, maka seluruh child nya juga bisa mendapatkan data tersebut
// context bersifat immutable, setelah context dibuat, maka datanya atau isinya tidak bisa diubah
// jikalau isi nya ditambahkan atau diubah, maka secara otomatis akan membuat child context baru
