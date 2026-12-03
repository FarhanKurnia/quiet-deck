# Digital Card Companion

Digitalisasi permainan kartu kooperatif untuk 2–8 pemain di lokasi yang sama. Aturan dan scope MVP mengikuti [PRD](docs/PRD.md).

## Status proyek

Frontend M3 memakai nama tampilan sementara **Quiet Deck** dan menyediakan Home, Lobby, Gameplay, serta Result untuk 2–8 pemain. Hand pertama kali muncul saat host menekan Start Round. Modal status menampilkan hasil Pause, Mistake, atau Star Used dari snapshot server. Setiap room menampung hingga delapan orang dan level maksimum untuk semua grup adalah 12. Backend menyediakan game engine, room privat, autentikasi sesi, dan WebSocket dengan heartbeat.

- `server/internal/game` berisi aturan, transisi state, dan proyeksi state per pemain.
- `server/internal/room` mengelola roster, sesi, deduplikasi, dan timer lifecycle.
- `server/internal/transport` menyediakan HTTP dan WebSocket melalui Gin.
- `web/src` berisi UI React, TypeScript, dan Tailwind serta client WebSocket. `web/e2e` berisi pengujian browser multi-client.
- [Black-box test cases](docs/blackbox-test-cases.md) mencatat checklist lokal dan regresi house rules.
- [Kontrak HTTP dan WebSocket](docs/protocol.md) mencatat format pesan dan lifecycle koneksi.
- [Deployment](docs/deployment.md) memuat setup Vite, Docker Compose, image produksi, dan Render Free.

## Menjalankan lokal

Gunakan Go 1.23+ dan Node.js 22.12+ atau 24+. Dari direktori proyek, jalankan backend dengan hot reload.

```sh
go run github.com/air-verse/air@v1.61.7 -c .air.toml
```

Dari terminal lain, pasang dependensi frontend dan jalankan Vite.

```sh
npm --prefix web ci
npm --prefix web run dev
```

Buka `http://127.0.0.1:5173`. Alternatifnya, jalankan `docker compose up --build`. Untuk akses smartphone lewat LAN, atur `PUBLIC_ORIGIN` ke URL Vite yang dipakai semua pemain, misalnya `http://192.168.1.20:5173`. [Instruksi LAN dan Compose](docs/deployment.md#local-development)

- `PUBLIC_ORIGIN` menentukan origin browser yang diterima. Default development adalah `http://127.0.0.1:5173`. Gunakan origin LAN lengkap ketika browser mengakses layanan lewat alamat lain.
- Go bind ke `0.0.0.0` pada `PORT` atau fallback `8080`. Vite menggunakan `API_PROXY_TARGET` untuk meneruskan `/api`, `/ws`, dan `/health`. Atur keduanya jika port backend diubah.
- `APP_ENV=production` mengaktifkan cookie `Secure` dan mewajibkan `PUBLIC_ORIGIN` HTTPS.
- `ROOM_IDLE_TTL` mengatur expiry lobby atau terminal dalam format durasi Go, misalnya `30m`, yang juga merupakan default.

## Verifikasi

```sh
go test -race -cover ./server/...
go vet ./server/...
go build ./server/...
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
```

Untuk E2E dari `web/`, jalankan `npx playwright install chromium webkit`, lalu `npm run test:e2e`. Playwright menjalankan dua server lokal sementara dan memakai browser context terpisah untuk tiap pemain. Uji meliputi grup berisi 2, 3, 4, 5, dan 8 pemain, mistake, star, refocus, reconnect, Play Again, dan layout 12 kartu. Build frontend menghasilkan `web/dist/`. Image produksi menyajikan build ini lewat Gin pada port yang sama dengan REST dan WebSocket.
