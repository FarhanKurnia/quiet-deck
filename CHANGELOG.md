# Changelog

## Unreleased

- Menata README dengan alur bermain, setup lokal dan LAN, opsi deployment Railway dan Render, serta cara menjalankan tes.
- Mendokumentasikan riwayat rilis awal.
- Menetapkan Quiet Deck sebagai identitas proyek dan mencatat The Mind sebagai inspirasi.
- Mengganti label dan ikon Star di antarmuka dengan Sync Token serta memperbarui contoh kartu di dokumentasi dan tes.

## 2026-12-04 · Rilis awal

- Menyediakan Home, Lobby, Gameplay, dan Result untuk permainan tatap muka. Pemain bergabung dengan nickname dan kode room atau invite link.
- Menerapkan house rules untuk 2–8 pemain dengan level maksimum 12. Nyawa awal mengikuti jumlah pemain hingga maksimum lima. Tim memulai dengan satu bintang.
- Membuka hand privat saat host menekan **Start Round**. Menampilkan **Get Ready**, **Paused**, **Mistake**, **Star Used**, dan **Level Complete** sebagai modal. Hanya host yang dapat memulai atau melanjutkan ronde.
- Menyinkronkan tumpukan kartu, resource, dan hasil aksi dari server melalui WebSocket. Menambahkan heartbeat, reconnect selama sesi masih tersedia, serta **Play Again**.
- Menambahkan setup lokal dengan Vite dan Air, Docker Compose untuk LAN, serta image produksi yang menyajikan React, REST, dan WebSocket lewat Gin. GitHub Actions memverifikasi image pada port 8080 dan 9090.
- Menambahkan Blueprint Render. Deployment awal diverifikasi di Railway dengan `GET /health` 200, HTTPS/WSS, cookie sesi `Secure`, create/join room, dan reconnect.
- Mencatat checklist black-box dan regresi untuk house rules, buka kartu, serta modal status ronde.

Commit rilis awal `21b531a`.
