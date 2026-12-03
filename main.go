package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `
		<!DOCTYPE html>
		<html>
		<head><title>UTS 2620027</title></head>
		<body style="font-family: sans-serif; text-align: center; margin-top: 100px;">
			<h1>Halo nama saya [HAPPY RIZKI AMALIA] 2620027 dari STMIK AB</h1>
			<p>Selamat datang di project UTS saya</p>
			<br>
			<a href="/tentang">Tentang Kami</a>
		</body>
		</html>
		`)
	})

	http.HandleFunc("/tentang", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `
		<!DOCTYPE html>
		<html>
		<head><title>Tentang Kami</title></head>
		<body style="font-family: sans-serif; text-align: center; margin-top: 100px;">
			<h1>Tentang Kami</h1>
			<p>Ini adalah project UTS 2620027</p>
			<p>Dibuat dengan Go</p>
			<br>
			<a href="/">Kembali ke Beranda</a>
		</body>
		</html>
		`)
	})

	fmt.Println("Server jalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
