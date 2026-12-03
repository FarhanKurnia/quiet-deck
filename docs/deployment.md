# Deployment

Panduan ini memuat setup development M3 dan konfigurasi produksi M4 sesuai [PRD §8](PRD.md#8-technical-design).

## Local Development

Frontend `web/` dijalankan oleh Vite dengan HMR. Backend `server/` memakai Air untuk rebuild dan restart otomatis saat file Go berubah. Kedua proses bisa dijalankan langsung di host melalui [instruksi README](../README.md), atau dalam dua service development Docker Compose. Perubahan Go yang me-restart backend mengakhiri room dan sesi di memori.

Vite mendengarkan di `0.0.0.0:5173` dan meneruskan `/api/*`, `/ws/*`, dan `/health` ke target `API_PROXY_TARGET`. Compose memublikasikan port Vite dan mengarahkan proxy ke `http://server:8080` di jaringan internal. WebSocket gameplay dan HMR memakai port Vite yang diakses browser.

1. Hubungkan smartphone dan komputer ke jaringan yang sama dan izinkan koneksi masuk ke port 5173 pada komputer.
2. Ganti contoh IP di bawah dengan alamat LAN komputer. Jalankan salah satu mode dari direktori proyek.

   ```sh
   PUBLIC_ORIGIN=http://192.168.1.20:5173 docker compose up --build
   ```

   Untuk mode langsung di host, jalankan `PUBLIC_ORIGIN=http://192.168.1.20:5173 go run github.com/air-verse/air@v1.61.7 -c .air.toml`, lalu jalankan Vite sesuai README.
3. Buka URL LAN tersebut dari semua perangkat, termasuk browser di komputer. Buat room, salin kode atau invite link, dan join dari perangkat kedua. Pada browser yang membatasi akses clipboard lewat HTTP, masukan salin manual tersedia.
4. Ubah komponen React untuk memverifikasi HMR, lalu ubah file Go untuk memverifikasi restart otomatis dan alur sesi berakhir. Cek jalur proxy dari `http://192.168.1.20:5173/health`.

Referensi konfigurasi host dan proxy tersedia di [Vite Server Options](https://vite.dev/config/server-options).

## Production image

Multi-stage `Dockerfile` menggunakan satu tahap untuk memasang dependensi frontend dan menghasilkan aset Vite, satu tahap untuk mengompilasi server Go, lalu satu tahap runtime dengan binary Go dan aset React. Gin menyajikan aset, halaman SPA, REST API, WebSocket, dan health check. Host, port, dan skema URL aplikasi ditentukan saat runtime. Frontend memakai path REST relatif dan membentuk URL WebSocket dari origin halaman.

| Konfigurasi | Nilai |
|---|---|
| Listener Go | `0.0.0.0` |
| `PORT` | Nilai yang diberikan hosting atau fallback `8080` |
| `APP_ENV` | `production` untuk cookie `Secure` dan `development` untuk LAN HTTP |
| `PUBLIC_ORIGIN` | Satu origin browser lengkap. Jika kosong di produksi, server memakai `RENDER_EXTERNAL_URL` |
| `STATIC_DIR` | Direktori aset. Image memakai `/app/web/dist` |
| Health Check Path | `/health` |

Workflow Production image membangun dan menjalankan image pada push ke `main`. Jalankan smoke test yang sama secara lokal dari direktori proyek. Gunakan konfigurasi development untuk smoke test HTTP lokal dan konfigurasi produksi untuk verifikasi WSS serta cookie di Render.

```sh
docker build -t digital-card-companion .
docker run --rm -p 127.0.0.1:8080:8080 \
  -e APP_ENV=development -e PUBLIC_ORIGIN=http://127.0.0.1:8080 \
  digital-card-companion
```

Dari terminal kedua, jalankan `curl -i http://127.0.0.1:8080/health`. Ulangi dengan `-e PORT=9090`, port mapping `127.0.0.1:9090:9090`, dan origin berport 9090 untuk memverifikasi override. Uji juga render halaman, reload invite link, respons API, serta WebSocket upgrade pada origin yang sama.

## Render Free Web Service

1. Hubungkan repo di Render Dashboard dan buat **Blueprint** dari branch yang berisi `render.yaml`. Blueprint membuat satu Docker Web Service Free di Singapore dengan health check `/health` dan auto-deploy nonaktif. Terapkan rilis berikutnya melalui **Manual Deploy** setelah verifikasi. [Render Blueprints](https://render.com/docs/infrastructure-as-code)
2. Untuk setup manual, buat **Web Service** dari repositori dan branch aplikasi. Gunakan root yang berisi `Dockerfile`, `go.mod`, `server/`, dan `web/`.
3. Pilih **Docker** sebagai runtime dan **Free** sebagai instance type. Gunakan `./Dockerfile` relatif terhadap root service dan command bawaan image. Jalankan satu instance. [Docker on Render](https://render.com/docs/docker)
4. Image sudah menyetel `APP_ENV=production`. Render menyediakan `RENDER_EXTERNAL_URL` sebagai origin HTTPS dan `PORT` untuk listener internal. Setel `PUBLIC_ORIGIN` hanya jika pemain mengakses aplikasi lewat domain publik lain. Browser memakai port HTTPS publik. [Render Default Environment Variables](https://render.com/docs/environment-variables)
5. Atur **Health Check Path** ke `/health`. Setelah deployment diotorisasi dan selesai, verifikasi URL publik mengembalikan HTTP 200 pada path tersebut. [Render Health Checks](https://render.com/docs/health-checks)
6. Buka URL HTTPS dari dua browser context, create/join room, dan periksa bahwa URL WebSocket memakai `wss:` dengan host serta port yang sama. Simulasikan koneksi putus lalu reconnect selama instance masih hidup. Verifikasi identitas dan snapshot dipulihkan. Uji restart atau redeploy di luar sesi bermain untuk memverifikasi pesan sesi berakhir. [WebSockets on Render](https://render.com/docs/websocket)

Render Free melakukan spin-down setelah 15 menit tanpa trafik masuk. Cold start biasanya sekitar satu menit, dan platform dapat me-restart instance. Karena room dan sesi tersimpan di memori, spin-down, restart, dan redeploy menghapus state proses lama. Heartbeat mendeteksi koneksi mati dan reconnect dapat memulihkan sesi yang masih ada dalam proses aktif. Catat cold-start terpisah dari pengukuran latency LAN. [Render Free Web Services](https://render.com/docs/free#free-web-services)
