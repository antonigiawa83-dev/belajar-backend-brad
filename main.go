package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"log"
	_ "github.com/mattn/go-sqlite3"
)

// Konfigurasi Kunci Dapur
const (
	ADMIN_USER = "antoni"
	ADMIN_PASS = "giawa123" // Ganti password ini sesuka Anda!
)

func main() {
	db, err := sql.Open("sqlite3", "./dapur_antoni.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.Exec("CREATE TABLE IF NOT EXISTS menu (id INTEGER PRIMARY KEY AUTOINCREMENT, nama TEXT)")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// --- SISTEM KEAMANAN (LOGIN) ---
		user, pass, ok := r.BasicAuth()
		if !ok || user != ADMIN_USER || pass != ADMIN_PASS {
			w.Header().Set("WWW-Authenticate", `Basic realm="Dapur Eksklusif Antoni Giawa"`)
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Akses Ditolak! Anda bukan Chef Antoni.")
			return
		}

		// --- LOGIKA SETELAH LOGIN BERHASIL ---
		
		// Logika Hapus
		idHapus := r.URL.Query().Get("hapus")
		if idHapus != "" {
			db.Exec("DELETE FROM menu WHERE id = ?", idHapus)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Logika Tambah
		if r.Method == http.MethodPost {
			menuBaru := r.FormValue("nama_menu")
			if menuBaru != "" {
				db.Exec("INSERT INTO menu (nama) VALUES (?)", menuBaru)
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Tampilan Mewah
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		rows, _ := db.Query("SELECT id, nama FROM menu ORDER BY id DESC")
		defer rows.Close()

		fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Secure Dapur Antoni</title>
			<style>
				body { margin: 0; padding: 0; font-family: 'Segoe UI', sans-serif; background: #020617; color: white; display: flex; justify-content: center; align-items: center; min-height: 100vh; }
				.gold-frame { padding: 8px; background: linear-gradient(135deg, #bf953f, #fcf6ba, #b38728, #fbf5b7, #aa771c); border-radius: 40px; }
				.card { background: #0f172a; padding: 2.5rem; border-radius: 35px; width: 400px; text-align: center; }
				h1 { color: #fcf6ba; font-size: 1.8rem; }
				.lock-icon { font-size: 0.8rem; color: #4ade80; margin-bottom: 20px; border: 1px solid #4ade80; padding: 4px 10px; border-radius: 20px; display: inline-block; }
				form { margin-bottom: 25px; display: flex; gap: 10px; }
				input { flex: 1; padding: 12px; border-radius: 12px; border: 1px solid #334155; background: #1e293b; color: white; outline: none; }
				.btn-add { background: #fbbf24; color: #422006; border: none; padding: 10px 15px; border-radius: 12px; font-weight: bold; cursor: pointer; }
				ul { list-style: none; padding: 0; }
				li { background: rgba(255, 255, 255, 0.05); margin: 10px 0; padding: 15px; border-radius: 15px; display: flex; justify-content: space-between; align-items: center; border-left: 4px solid #d4af37; }
				.btn-delete { color: #ef4444; text-decoration: none; font-size: 0.7rem; font-weight: bold; border: 1px solid #ef4444; padding: 4px 8px; border-radius: 8px; }
			</style>
		</head>
		<body>
			<div class="gold-frame">
				<div class="card">
					<div class="lock-icon">🔒 SECURE ACCESS: %s</div>
					<h1>Antoni Giawa</h1>
					<form method="POST">
						<input type="text" name="nama_menu" placeholder="Menu baru..." required>
						<button type="submit" class="btn-add">Tambah</button>
					</form>
					<ul>`, ADMIN_USER)

		for rows.Next() {
			var id int
			var nama string
			rows.Scan(&id, &nama)
			fmt.Fprintf(w, "<li><span>✨ %s</span> <a href='/?hapus=%d' class='btn-delete'>HAPUS</a></li>", nama, id)
		}

		fmt.Fprintf(w, `
					</ul>
				</div>
			</div>
		</body>
		</html>
		`)
	})

	fmt.Println("🚀 Dapur Antoni Terkunci! Akses di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}