package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Menentukan charset agar huruf terbaca normal di semua browser
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		var wg sync.WaitGroup
		// Daftar menu restoran Anda
		menuRestoran := []string{"Sate Padang Pro", "Nasi Goreng Spesial", "Ayam Bakar Madu", "Es Teh Manis Jumbo"}
		hasilMasak := make(chan string, len(menuRestoran))

		for _, m := range menuRestoran {
			wg.Add(1)
			go func(menu string) {
				defer wg.Done()
				time.Sleep(1 * time.Second)
				hasilMasak <- menu
			}(m)
		}

		go func() {
			wg.Wait()
			close(hasilMasak)
		}()

		fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Dapur Pro Antonigiawa</title>
			<style>
				body { margin: 0; padding: 0; font-family: 'Segoe UI', sans-serif; background: #0f172a; color: white; display: flex; justify-content: center; align-items: center; height: 100vh; }
				.card { background: #1e293b; padding: 2.5rem; border-radius: 24px; box-shadow: 0 20px 50px rgba(0,0,0,0.5); border: 1px solid #334155; text-align: center; width: 350px; }
				h1 { color: #38bdf8; font-size: 1.8rem; margin-bottom: 5px; }
				.status { display: inline-block; padding: 5px 15px; background: #064e3b; color: #4ade80; border-radius: 20px; font-size: 0.75rem; font-weight: bold; margin-bottom: 2rem; }
				ul { list-style: none; padding: 0; text-align: left; }
				li { background: #334155; margin: 10px 0; padding: 15px; border-radius: 12px; font-size: 1rem; border-left: 4px solid #38bdf8; }
				.check { color: #38bdf8; margin-right: 10px; font-weight: bold; }
				.footer { margin-top: 2rem; font-size: 0.8rem; color: #94a3b8; line-height: 1.5; }
			</style>
		</head>
		<body>
			<div class="card">
				<h1>Dapur Antonigiawa</h1>
				<div class="status">ONLINE & READY</div>
				<ul>`)

		for p := range hasilMasak {
			fmt.Fprintf(w, "<li><span class='check'>(+)</span> %s</li>", p)
		}

		fmt.Fprintf(w, `
				</ul>
				<div class="footer">
					Pesaing Berat Brad Fitzpatrick<br>
					Level: Backend Apprentice
				</div>
			</div>
		</body>
		</html>
		`)
	})

	fmt.Println("🚀 Server Atonigiawa aktif di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}