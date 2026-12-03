# Quiet Deck

Quiet Deck adalah game kartu kooperatif independen untuk **2–8 orang yang bermain tatap muka**. Setiap pemain memakai browser di HP untuk melihat kartu pribadi dan tumpukan bersama. Pemain masuk dengan nickname dan kode room.

![Halaman awal Quiet Deck dengan pilihan Create Room dan Join Room](docs/image.png)

## Cara bermain

1. Host memilih **Create Room** dan membagikan kode atau invite link. Setelah minimal dua pemain terhubung, host memilih **Start Game** untuk mengunci daftar pemain.
2. Sepakati kesiapan di meja. Host menekan **Start Round**, lalu masing-masing pemain melihat kartunya sendiri.
3. Mainkan kartu terkecil di tanganmu saat dirasa tepat. Setiap pemain bisa memilih **Pause**. Host bisa memakai **Use Sync Token** setelah semua setuju secara langsung.
4. Tim menang setelah menyelesaikan level 12 dengan nyawa tersisa. Host bisa memilih **Play Again** dari layar hasil.

Aturan lengkap dan kriteria penerimaan ada di [PRD](docs/PRD.md).

Quiet Deck terinspirasi dari The Mind karya Wolfgang Warsch. Proyek ini dikembangkan secara independen dan tidak berafiliasi dengan pencipta atau penerbit The Mind. [Referensi permainan](https://www.nsv.de/wp-content/uploads/2024/04/TheMind_GB.pdf)

## Menjalankan lokal

Siapkan Go 1.23+ dan Node.js seri 22 mulai versi 22.12, atau Node.js 24+. Jalankan backend dari root repo.

```sh
go run github.com/air-verse/air@v1.61.7 -c .air.toml
```

Di terminal lain, jalankan frontend.

```sh
npm --prefix web ci
npm --prefix web run dev
```

Buka `http://127.0.0.1:5173`. Jika memakai Docker, jalankan `docker compose up --build` dari root repo.

Untuk bermain dari beberapa HP, sambungkan perangkat ke Wi-Fi yang sama. Setel `PUBLIC_ORIGIN` pada backend atau Compose ke URL LAN komputer, misalnya `http://192.168.1.20:5173`. Gunakan URL itu di semua perangkat. [Panduan LAN dan Docker Compose](docs/deployment.md#local-development)

## Deployment

Image produksi menjalankan satu proses Go. Gin melayani frontend React, REST API, WebSocket, dan `GET /health` pada listener yang sama. Backend memakai `PORT` dari environment, dengan fallback `8080`. Room dan sesi disimpan di memori dan akan hilang saat proses server berhenti atau diganti.

- **Railway** · Hubungkan repo GitHub, pilih branch `main`, lalu buat domain di **Public Networking**. Setel `PUBLIC_ORIGIN` ke URL HTTPS domain yang dibuat, tanpa garis miring di akhir, dan gunakan `/health` sebagai health check. [Dockerfile di Railway](https://docs.railway.com/builds/dockerfiles) · [Domain Railway](https://docs.railway.com/networking/domains/working-with-domains)
- **Render** · Gunakan Blueprint `render.yaml` atau buat Docker Web Service secara manual. Image memakai `RENDER_EXTERNAL_URL` jika `PUBLIC_ORIGIN` kosong. [Panduan image produksi dan Render](docs/deployment.md#production-image)

## Pengujian

```sh
go test -race -cover ./server/...
go vet ./server/...
go build ./server/...
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
```

Untuk pengujian browser multi-pemain, jalankan dari root repo setelah memasang dependensi frontend.

```sh
cd web
npx playwright install chromium webkit
npm run test:e2e
```

GitHub Actions membangun dan menguji image produksi pada push ke `main`.

## Dokumentasi

- [Kontrak HTTP dan WebSocket](docs/protocol.md)
- [Checklist black-box dan playtest](docs/blackbox-test-cases.md)
- [Riwayat perubahan](CHANGELOG.md)
- [Lisensi MIT](LICENSE)
