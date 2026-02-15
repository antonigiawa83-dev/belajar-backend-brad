package main

import (
	"fmt"
	"sync" // Ini library tambahan untuk Papan Checklist
	"time"
)

// Fungsi masak sekarang menerima 'Papan Checklist' (wg)
func masak(menu string, detik time.Duration, wg *sync.WaitGroup) {
	// Selesai masak, koki akan mencentang papan (Done)
	defer wg.Done() 

	fmt.Printf("👨‍🍳 Koki mulai masak: %s...\n", menu)
	time.Sleep(detik * time.Second)
	fmt.Printf("✅ %s SIAP DISAJIKAN!\n", menu)
}

func main() {
	fmt.Println("🚀 DAPUR BACKEND PRO AKTIF (Sistem WaitGroup)")

	// 1. Siapkan Papan Checklist
	var papanChecklist sync.WaitGroup

	// 2. Kita mau masak 3 menu, jadi kita tambah 3 poin di papan
	papanChecklist.Add(3)

	// 3. Masak barengan (Concurrency)
	go masak("Nasi Goreng", 3, &papanChecklist)
	go masak("Es Teh Manis", 1, &papanChecklist)
	go masak("Ayam Bakar", 5, &papanChecklist)

	// 4. Perintah 'Wait' ini yang bikin keren: 
	// Dapur TIDAK AKAN tutup sampai semua checklist dicentang (Done)
	fmt.Println("⏳ Menunggu semua koki lapor selesai...")
	papanChecklist.Wait() 

	fmt.Println("\n💰 SEMUA MATANG SEMPURNA! Dapur tutup dengan aman.")
}