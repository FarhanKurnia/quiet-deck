# Product Requirements Document — Quiet Deck

**Versi:** 1.4 (identitas Quiet Deck dan Sync Token) | **Tanggal:** 4 Desember 2026 | **Status:** Draft siap implementasi dan review | **Nama produk:** Quiet Deck

## 1. Ringkasan produk
Quiet Deck adalah permainan kartu kooperatif independen yang dirancang untuk dimainkan lewat browser HP di meja yang sama. Semua pemain berkumpul di lokasi dan waktu yang sama, masing-masing memakai smartphone. Web menyediakan kartu pribadi dan tumpukan bersama yang tersinkronisasi, serta otomatis mengelola aturan. Interaksi sosial tetap fisik. Tidak perlu layar tambahan, instalasi, maupun akun. Bermain tatap muka tidak berarti jaringan harus offline: perangkat harus dapat mencapai server yang sama, melalui internet atau LAN.

**Vision:** Digital cards, physical interaction.

### Tujuan dan indikator keberhasilan
- 2–8 orang dapat memulai permainan dengan nickname dan kode room tanpa bantuan developer.
- Seluruh level dapat diselesaikan sesuai aturan, termasuk kesalahan, sync token, bonus, kemenangan dan kekalahan.
- Kartu rahasia tidak pernah dikirim ke pemain lain; semua perangkat konsisten setelah aksi dan reconnect.
- Target awal playtest (usulan): room siap dalam 60 detik, update aksi p95 di bawah 300 ms pada jaringan lokal stabil, tanpa kehilangan/duplikasi aksi dalam pengujian konkurensi. Ukur, jangan klaim sebelum diuji.

## 2. Scope dan pengguna
**In scope:** Home, Lobby, Gameplay, Result; create/join private room, nickname, 2–8 pemain per game, game engine, private hand, shared pile, lives, sync tokens, pause/refocus, level rewards, reconnect, play again, responsive UI, basic sound/animation (opsional dan tidak menghambat aksi).

**Out of scope:** akun, database permanen, matchmaking publik, chat/voice/video, bot, leaderboard, achievement, histori lintas sesi, spectator, shared display tambahan, blind mode, monetisasi, native app, service worker offline penuh, multi-instance deployment.

**Persona:** kelompok teman yang berkumpul; host adalah pemain biasa dengan hak fasilitasi tambahan, bukan pemilik aturan atau kartu orang lain.

| Aksi | Host | Member |
|---|---|---|
| Create room / start game / play again | Ya | Tidak |
| Join / leave / melihat kartu sendiri / play card | Ya | Ya |
| Request refocus | Ya | Ya |
| Start/resume ronde | Ya | Tidak |
| Use Sync Token setelah kesepakatan fisik | Ya | Tidak |
| Ubah nyawa, kartu, reward secara manual | Tidak | Tidak |

Kewenangan host ini merupakan usulan baseline, bukan perubahan aturan dasar. Persetujuan penggunaan sync token dilakukan langsung di meja, tidak melalui voting digital.

## 3. User journey
1. Host memasukkan nickname dan membuat room dengan batas tetap delapan pemain. Server menghasilkan kode unik enam karakter dan session token.
2. Teman membuka URL yang sama, memasukkan nickname dan kode (atau membuka link undangan), masuk lobby. Lobby menampilkan daftar pemain dan kapasitas.
3. Host memulai game ketika minimal dua pemain sudah bergabung dan semua anggota lobby terhubung. Server mengunci roster saat game dimulai. Tidak perlu tombol ready individual; kesiapan disepakati fisik.
4. Server menyiapkan hand level 1 dan semua melihat modal Get Ready. Pemain melakukan ritual fokus fisik. Saat host menekan Start Round dan server masuk PLAYING, tiap pemain menerima kartu miliknya.
5. Semua bebas memainkan kartu terkecil pribadi kapan pun tanpa giliran. Server memperbarui tumpukan, mengecek kesalahan dan menyelesaikan level.
6. Jika salah, refocus, menggunakan sync token atau koneksi putus, permainan berhenti sesuai state. Host melanjutkan setelah semua siap.
7. Hand level berikutnya disiapkan otomatis setelah ringkasan level. Pemain menerimanya saat host kembali memulai ronde.
8. Victory/Game Over ditampilkan serentak; host dapat memilih Play Again untuk kembali ke lobby dengan pemain yang masih terhubung. Room code tetap sama. Pemain dapat bergabung atau keluar sebelum start berikutnya. Server membuat game ID baru dan menghitung resource awal dari roster saat itu.

## 4. Business rules
### BR-01 Setup
House rules yang disetujui berlaku untuk 2–8 pemain. Level maksimum adalah 12 untuk semua ukuran grup. Nyawa awal mengikuti jumlah pemain, dengan maksimum 5. Semua game dimulai dengan 1 sync token. Pada level 12 dengan delapan pemain, server membagikan 96 kartu dan menyisakan empat kartu di deck.

Deck terdiri dari angka unik 1–100. Setiap level mengocok ulang seluruh deck secara server-side (termasuk kartu yang digunakan sebelumnya), membagikan sejumlah kartu sesuai nomor level kepada setiap pemain tanpa replacement. Kartu yang tidak dibagikan tidak diperlihatkan. Hand diurutkan naik. Shared pile dan discard direset setiap level; nyawa dan sync token diteruskan. Batasnya 5 nyawa dan 3 sync token.

### BR-02 Play card
Tidak ada turn, timer, countdown, indikator hover, rekomendasi timing atau komunikasi angka. Hanya kartu terkecil di hand masing-masing yang dapat dimainkan; satu aksi per kartu. Client tidak menentukan hasil. Server memverifikasi sesi, room, game, fase ronde, kepemilikan dan minimum hand. Jika valid, kartu keluar dari hand dan masuk pile. Jika tidak ada kartu lebih kecil di seluruh hand tersisa, aksi benar. Jika ada, jalankan BR-03. Aksi yang tidak sah secara teknis (misal kartu bukan miliknya) ditolak tanpa penalti.

### BR-03 Kesalahan urutan
Jika kartu X dimainkan sementara masih ada kartu bernilai < X pada hand siapa pun, kurangi tepat satu nyawa (bukan per kartu salah); buang seluruh kartu tersisa < X ke discard terpisah dan tampilkan angka discard secara terbuka. X tetap berada di shared pile. Jika nyawa habis: GAME_OVER langsung, bahkan bila semua hand habis. Jika masih hidup dan semua hand kosong: selesaikan level. Selain itu, pause untuk refocus; lanjut dengan hand tersisa, tidak mengulang level. Misalnya, Ana memegang 46 dan 82, Bima memegang 17 dan 95, dan Citra memegang 38 dan 57. Saat Ana memainkan 46, tim kehilangan satu nyawa. Server membuang 17 dan 38. Pile top menjadi 46, dan tim masih memegang 82, 95, serta 57 di tangan masing-masing.

### BR-04 Sync Token
Pemain mengusulkan secara fisik. Setelah semua setuju, host menekan Use Sync Token lalu konfirmasi bahwa semua setuju. Aksi hanya pada PLAYING, sync token >0, minimal satu hand berisi kartu. Server melakukan transaksi atomik: pakai 1 sync token, buang tepat kartu minimum dari masing-masing hand yang tidak kosong, tampilkan angka yang dibuang pada overlay. Pemain dengan hand kosong dilewati. Shared pile tidak berubah. Jika semua hand habis, selesaikan level; jika tidak, masuk PAUSED untuk refocus. Tidak ada penalti nyawa karena penggunaan sync token. Cancel tidak mengubah resource; modal konfirmasi lokal tidak menghentikan permainan sebelum server menerima aksi.

### BR-05 Refocus
Siapa pun dapat meminta pause saat PLAYING. Tidak boleh memainkan kartu selama pause. Host resume setelah semua siap fisik dan terhubung. Tidak ada biaya nyawa atau sync token; kartu dan pile tidak berubah. Pause karena kesalahan atau penggunaan sync token memiliki ringkasan hasil. Jangan menambah ready/voting individual pada MVP.

### BR-06 Level completion dan reward
Level selesai jika semua hand kosong dan lives >0, terlepas dari apakah sebagian kartu dibuang akibat kesalahan atau penggunaan sync token. Reward tepat sekali ketika menyelesaikan level berikut:
| Level selesai | Reward |
|---|---|
| 2, 5, 8 | +1 sync token (cap 3) |
| 3, 6, 9 | +1 life (cap 5) |
| Lainnya | Tidak ada |
Reward juga berlaku pada level terakhir apabila ada; kemudian victory. Bila belum final, tampilkan ringkasan level singkat (usulan 1,5 detik), deal level berikutnya otomatis dan masuk PREPARING. Tidak ada auto-start permainan sebelum host menekan Start Round. Pile level sebelumnya tidak dibawa.

### BR-07 Game end
GAME_OVER bila lives=0; VICTORY bila level maksimum selesai dengan lives>0. GAME_ABORTED terpisah jika sesi tidak dapat dilanjutkan karena pemain keluar permanen/timeout. Semua terminal state menolak gameplay. Result menampilkan status, level yang diselesaikan, nyawa dan sync token tersisa, dan aksi kembali ke home/play again. Tidak ada statistik kompetitif antar pemain.

## 5. Functional requirements dan acceptance criteria
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-01 | Create room | Nickname valid. Kapasitas selalu delapan. Kode unik dan pembuat otomatis menjadi host. Input tidak valid ditolak. |
| FR-02 | Join room | Kode valid, room di lobby dan masih di bawah delapan pemain. Nickname unik case-insensitive dalam room. Kode salah, room penuh, dan game aktif menampilkan pesan yang jelas. |
| FR-03 | Lobby | Daftar dan status pemain live. Hanya host dapat start jika ada minimal dua pemain dan semua anggota terhubung. Roster dikunci saat start. Leave di lobby memperbarui daftar. |
| FR-04 | Deal | Setiap hand berisi L kartu unik dalam rentang 1–100; tidak ada duplikasi antar hand, termasuk 96 kartu pada level 12 dengan delapan pemain. Client hanya menerima hand sendiri setelah ronde dimulai. |
| FR-05 | Start round | Hanya host bisa start saat PREPARING dan semua terhubung. Snapshot PREPARING serta reconnect sebelum start tidak memuat angka hand. Transisi PLAYING membuka hand masing-masing dan langsung mengizinkan aksi play. |
| FR-06 | Play | Tap kartu minimum sendiri menampilkan pile top yang sama di seluruh client; tidak ada turn atau konfirmasi. |
| FR-07 | Error | Satu aksi salah mengurangi satu nyawa; semua kartu lebih kecil dibuang; jika masih hidup ronde dapat dilanjutkan. |
| FR-08 | Sync Token | Host mengonfirmasi dan memakai satu sync token. Kartu minimum dari setiap hand berisi kartu dibuang. Pile tetap. Aksi ditolak jika token habis. |
| FR-09 | Refocus | Semua dapat pause; host resume; aksi play selama pause ditolak tanpa penalti. |
| FR-10 | Level | Hand habis memicu reward tepat sekali; level berikutnya deal ulang; nyawa dan sync token diteruskan. |
| FR-11 | Terminal | Zero life selalu game over sebelum reward; level 12 selesai dengan nyawa tersisa menghasilkan victory; terminal menolak aksi game. |
| FR-12 | Reconnect | Reload/token valid mengembalikan identitas, kartu yang sama dan snapshot terbaru; tidak membuat pemain baru. |
| FR-13 | Play again | Host mengembalikan room ke lobby; pemain dapat bergabung atau keluar, lalu start berikutnya memakai game ID baru dan setup awal berdasarkan roster baru. |
| FR-14 | Responsive | UI berfungsi pada viewport 320–430 px dan desktop, termasuk hand 12 kartu dan tujuh pemain lain; tidak ada overflow halaman. |
| FR-15 | Isolation | Room berbeda tidak menerima event atau private data satu sama lain; host tidak dapat melihat hand member. |

## 6. UX specification
Mobile portrait first; dark neutral background, kartu terang, angka besar, status nyawa merah dan sync token emas dengan angka/label (tidak hanya warna). Identitas visual orisinal. UI English ringkas sebagai baseline; dokumen Indonesia. Tidak ada ilustrasi atau aset asli permainan yang disalin.

### Home
Nickname, Create Room, Join Room (kode), error inline, tombol dengan loading/disabled saat request berlangsung. Nickname 2–20 karakter, trim whitespace. Kode enam karakter case-insensitive, tanpa karakter ambigu (usulan alphabet). Link undangan mengisi kode otomatis, tidak membawa token.

### Lobby
Kode besar, Copy Code/Invite Link, daftar nama + host label + connected, jumlah pemain/kapasitas, Leave, Start Game khusus host, alasan jika belum bisa start. Tidak perlu ready toggle; kesepakatan langsung.

### Gameplay (baseline prototype)
```text
┌──────────────────────────────┐
│ ROOM A8K2XZ        Connected │
│          LEVEL 3 / 12        │
│    LIVES 4 · SYNC TOKENS 1   │
│          SHARED PILE         │
│          ┌────────┐          │
│          │   12   │          │
│          └────────┘          │
│   P2: 2    P3: 1    P4: 3    │
│ ──────────────────────────── │
│       YOUR HAND · 3          │
│   [ 23 ]   [ 48 ]   [ 86 ]   │
│ Tap your lowest card to play │
│      Use Sync Token   Pause  │
└──────────────────────────────┘
```
- Shared pile menunjukkan kartu terakhir paling besar/jelas dan lapisan belakang dekoratif; empty state sebelum play. Discard tidak masuk pile.
- Nama dan jumlah kartu pemain lain boleh terlihat, bukan angkanya. Hand diurutkan naik; hanya minimum aktif. Kartu lainnya tetap terbaca. Untuk hand besar pakai grid atau horizontal scroll dalam area hand; minimum selalu mudah dijangkau; tidak menutupi pile/action.
- Tap satu kali, tanpa konfirmasi play; disable sementara pending ACK; animasi singkat setelah server menerima aksi, jangan mengunci aksi server karena animasi. Tidak boleh optimistic commit untuk aksi kartu. Jika koneksi hilang, disable aksi.
- Host melihat Use Sync Token (disabled jika tidak tersedia). Tombol Pause tersedia bagi semua saat PLAYING. Start Round dan Resume khusus host berada di modal dan terlihat tanpa menggulir halaman. Member melihat pesan menunggu host.
- Modal Get Ready, Paused, Mistake, Sync token used, dan Level Complete tampil di tengah dengan latar buram dan animasi singkat sesuai preferensi reduced motion. Kartu tetap tersembunyi selama Get Ready. Mistake menampilkan −1 Life, angka yang dimainkan, dan discard. Sync token used menampilkan −1 Sync Token dan discard. Daftar discard dapat digulir tanpa menyingkirkan tombol Resume. Jika aksi menyelesaikan level atau game, tampilkan detail aksi di Level Complete atau Result. Status Connection Lost tetap tersedia saat koneksi terputus.
- Aksesibilitas: target tap >=44 CSS px, kontras jelas, fokus keyboard, reduced motion, jangan hanya memakai warna, tidak ada audio wajib atau countdown terlihat. Hindari notifikasi yang membocorkan informasi pribadi.

### Result
Victory / Game Over / Game Interrupted; jumlah level selesai, level maksimum, serta nyawa dan sync token tersisa serta ringkasan aksi penutup jika terjadi mistake atau penggunaan sync token. Host Play Again, semua Back to Home; pemain lain dapat melihat status menunggu host. Jangan tampilkan ranking individu.

## 7. State machine
| State | Trigger | Next state |
|---|---|---|
| WAITING | host start valid | PREPARING |
| PREPARING | host start_round, semua connected | PLAYING |
| PLAYING | valid card, hand tersisa tanpa error | PLAYING |
| PLAYING | mistake, sync token, atau refocus, hand tersisa dan lives>0 | PAUSED |
| PLAYING | semua hand kosong, lives>0 | LEVEL_CLEAR |
| PLAYING | lives=0 | GAME_OVER |
| PAUSED | host resume, semua connected | PLAYING |
| LEVEL_CLEAR | final level | VICTORY |
| LEVEL_CLEAR | auto advance nonfinal | PREPARING |
| PREPARING/PLAYING/PAUSED/LEVEL_CLEAR | disconnect | CONNECTION_PAUSED |
| CONNECTION_PAUSED | semua kembali | PREPARING atau PAUSED (host resume); jika level clear, lanjut transisi terjadwal |
| CONNECTION_PAUSED | timeout / permanent leave | GAME_ABORTED |
| terminal | host play_again | WAITING |

Priority atomik: validasi aksi → mutate → cek lives=0 → cek semua hand kosong → pause bila diperlukan → snapshot. Timer transisi level harus memakai game ID/phase token agar callback lama tidak memengaruhi game baru. Koneksi pause menyimpan state asal; jangan deal ulang atau reward ulang.

## 8. Technical design
React + TypeScript + Vite dan Tailwind CSS di `web/`, Go + Gin dan WebSocket di `server/`. Gunakan React state selama cukup. Game engine Go tetap terpisah dari transport. Satu proses backend mengelola room dan sesi di memori dalam kedua mode.

### Local Development

- Jalankan Vite dan Go secara terpisah, langsung di host atau dengan Docker Compose. Vite menyediakan HMR dan Go memakai file watcher untuk rebuild serta restart. Restart Go menghapus sesi in-memory sesuai §9.
- Vite mendengarkan di `0.0.0.0:5173` dan mem-proxy `/api/*`, `/ws/*` dengan WebSocket upgrade, serta `/health` ke Go. Target proxy dikonfigurasi di sisi Vite agar dapat menjangkau proses Go di host atau service Go di jaringan Compose.
- Smartphone membuka `http://<lan-ip>:5173` dari jaringan yang sama. Buka port Vite di firewall dan gunakan origin LAN yang sesuai pada validasi WebSocket. Mode LAN HTTP memakai `ws:` dan cookie sesi development.

### Production Deployment

- Target utama adalah satu **Render Free Web Service** dengan runtime Docker. Multi-stage `Dockerfile` membangun React menjadi `web/dist/` dan mengompilasi Go. Image final berisi binary server dan aset statis yang dilayani Gin. Runtime hanya menjalankan Go.
- Gin menyajikan halaman dan aset React, REST API, WebSocket, dan `GET /health` dari satu listener pada `0.0.0.0:${PORT}`, dengan fallback `8080`. Fallback `index.html` melayani navigasi SPA, termasuk invite link. Respons API, upgrade WebSocket, dan aset yang hilang memakai handler atau error masing-masing.
- Reverse proxy Render menangani HTTPS dan WSS pada domain dan port publik yang sama. Go menerima trafik pada port internal yang diberikan Render. Cookie sesi produksi memakai `Secure` dan validasi Origin memakai origin HTTPS publik yang dikonfigurasi.
- Frontend memakai path REST relatif. URL WebSocket memakai host beserta port dari URL halaman dan memilih `wss:` untuk HTTPS atau `ws:` untuk HTTP. Build frontend bebas dari hardcoded localhost dan URL environment-specific.
- Jalankan satu instance dengan game state dan sesi in-memory. Deployment hanya memerlukan image aplikasi serta reverse proxy bawaan Render. Database, Redis, dan Nginx tambahan berada di luar rancangan ini.

Konfigurasi kedua mode dan langkah rilis dicatat di [Deployment](deployment.md).

```text
2–8 mobile browsers → HTTP + WebSocket → Go server
                                  ├ Room/session manager
                                  ├ Per-room serialized event loop
                                  ├ Pure game rules + state machine
                                  └ Per-player snapshot broadcaster
```
Satu goroutine/queue per room (atau mekanisme serialisasi ekuivalen); aksi, timer dan disconnect diproses sekuensial. Server adalah authoritative; urutan penerimaan server menentukan kartu hampir simultan. Jangan reorder berdasarkan client timestamp. Untuk mencegah aksi tertunda setelah pause/advance, sertakan gameId dan phaseId; phase berubah saat keluar/masuk fase bermain, bukan setiap kartu sukses. actionId unik untuk dedup/retry. stateVersion monotonik per room, client abaikan snapshot lama; reconnect mendapat snapshot penuh. ACK/error memuat actionId. Jangan mengirim seluruh internal GameState ke browser.

### Data model (konseptual)
- Room: code, hostPlayerId, capacity, players, game, stateVersion, lastActivity.
- Player: id, nickname, connected, private hand, session token reference (server-only), join order.
- Game: id, state, phaseId, level, maxLevel, lives, stars, pile, discarded, completedLevels, pauseReason, lastOutcome, pending transition.
- Snapshot publik: code, hostId, capacity, player list (id/name/connected/cardCount), gameId/phaseId/state, level/maxLevel, lives/stars, pileTop, pileCount, completedLevels, public outcome (discard yang sudah dibuka), stateVersion.
- Snapshot privat: public snapshot + selfId + own hand. `ownHand` kosong sebelum Start Round, termasuk saat CONNECTION_PAUSED atau GAME_ABORTED yang berasal dari fase sebelum start. Jangan serialize token, deck, private hand pemain lain, atau internal RNG state. Full pile disimpan server; client cukup top dan count.

### Transport contract (baseline, boleh disempurnakan tanpa mengubah rules)
HTTP `POST /api/rooms` menerima `{nickname}`, dan `POST /api/rooms/{code}/join` menerima `{nickname}`. Keduanya mengembalikan `{roomCode, playerId}` dan membuat cookie sesi acak kriptografis dengan `HttpOnly` serta `SameSite=Strict`. `GET /health` mengembalikan HTTP 200 saat instance siap menerima trafik. `/ws/{code}` mengautentikasi sesi sebelum snapshot pertama. Token tidak masuk URL atau log. Rincian ada di [Kontrak server](protocol.md).

| Client action | Payload tambahan |
|---|---|
| start_game | — |
| start_round | gameId, phaseId |
| play_card | gameId, phaseId, card |
| use_star | gameId, phaseId, confirmed=true |
| request_refocus | gameId, phaseId |
| resume_round | gameId, phaseId |
| play_again | gameId |
| leave_room | — |

Semua mutating event memakai actionId. Server mengirim snapshot per-player setelah perubahan, ack/error terarah, dan event outcome opsional untuk animasi. Contoh:
```json
{"type":"play_card","actionId":"unique-id","gameId":"g1","phaseId":3,"payload":{"card":23}}
```
Error codes: INVALID_INPUT, ROOM_NOT_FOUND, ROOM_FULL, GAME_ACTIVE, UNAUTHORIZED, NOT_HOST, INVALID_STATE, STALE_PHASE, INVALID_CARD, NO_STARS, PLAYER_DISCONNECTED, RATE_LIMITED. Error teknis tidak mengurangi nyawa. Pesan error tidak mengungkap kartu lawan.

## 9. Session, reconnect dan lifecycle
- Reload menggunakan token yang sama; sesi harus dibatasi pada room/pemain terkait. Satu koneksi aktif per identitas; koneksi baru menggantikan lama (disconnect lama tidak boleh menandai koneksi baru offline).
- Saat koneksi pemain putus selama game, pause untuk semua setelah deteksi heartbeat/transport. Grace period usulan 60 detik per pemain; reconnect mempertahankan state. Semua kembali → host resume (atau Start Round jika sebelumnya PREPARING); timeout → GAME_ABORTED. Explicit leave saat aktif → abort; tidak mengubah jumlah pemain di tengah game. Jika host putus saat game, tunggu reconnect, tidak transfer diam-diam.
- Lobby: explicit leave menghapus slot; host leave/timeout memindahkan host ke member connected paling awal (usulan). Disconnect lobby memberi grace 60 detik sebelum slot dilepas. Room kosong dihapus setelah grace; idle lobby/terminal 30 menit (configurable). Bersihkan goroutine, timer, session dan buffer dedup. Active room tidak dihapus hanya karena pemain sedang berpikir; tetapkan batas sesi operasional yang terdokumentasi bila diperlukan.
- Server restart menghapus room; tampilkan pesan sesi berakhir dan kembali ke Home. Tidak menjanjikan persistence.

## 10. Non-functional requirements
- Security: TLS produksi, validasi Origin WS, autentikasi per aksi, validasi payload/nickname (escape output), batas ukuran pesan dan rate limits create/join/action, kode room dihasilkan crypto random dengan collision check, token tidak tercatat di log. Kode room bukan token identitas. Shuffle server menggunakan sumber acak aman. Jangan log kartu private/token. Jangan percaya host sebagai server.
- Reliability: race-free, dedup actionId bounded per session/game, bounded outbound queues (slow client tidak memblokir room), dan cleanup pada expiry. Server mengirim WebSocket ping dan memakai pong deadline untuk mendeteksi koneksi mati. Disconnect diproses melalui antrean room. Client reconnect dengan bounded exponential backoff dan jitter, lalu merekonsiliasi snapshot penuh sebelum mengaktifkan kembali kontrol game. Heartbeat bekerja di transport tanpa memicu aksi game atau indikator timing.
- Deployment: build satu image, bind ke `PORT` atau fallback `8080`, serta `GET /health` untuk probe. Spin-down, cold start, restart, dan redeploy Render Free mengikuti batas platform. Reconnect memulihkan sesi bila proses server dan sesi masih ada. Kehilangan proses mengikuti alur sesi berakhir di §9.
- Performance: target awal 20 room simultan / 80 pemain pada satu instance untuk smoke/load test; p95 update <300 ms LAN stabil, dokumentasikan lingkungan dan hasil. Tidak ada jaminan jaringan publik. Tidak ada grace window untuk mengubah urutan kartu; latency dicatat untuk evaluasi playtest.
- Accessibility/mobile: sesuai UX; dukung browser mobile modern Safari/Chrome dan desktop; uji background tab, screen lock, refresh. Tidak perlu mencegah semua bentuk kode fisik; aturan sosial tanggung jawab pemain.

## 11. Testing dan acceptance end-to-end
Unit engine deterministic dengan injected deck/RNG (test-only): konfigurasi 2–8 pemain, kartu unik dan count tiap level, valid play, invalid ownership, invalid nonminimum, kesalahan multi-discard satu nyawa, zero life mengalahkan level clear/reward, sync token dengan hand kosong, sync token menghabiskan semua hand, cap reward, reward tidak berulang, reshuffle seluruh deck, final victory tiap konfigurasi, pause/resume, stale action, dedup, race play/play dan play/sync token. Test bahwa dua aksi yang datang hampir bersamaan diproses serial dan aksi dari fase lama tidak memicu penalti tambahan.

Integration WebSocket: create/join/full/invalid code, unauthorized host action, private snapshot isolation (termasuk host dan room lain), disconnect/reconnect pada setiap state, duplicate connection, expired token, level transition timer saat reconnect, leave/timeout, replay, server restart failure, cleanup. Jalankan `go test -race ./...`.

Frontend: unit/component untuk hand, pile, overlay, disabled actions, reconnect; E2E multi browser context (misalnya Playwright) untuk perjalanan grup berisi 2, 3, 4, 5, dan 8 pemain serta skenario kesalahan, sync token, dan replay; uji 320/375/430 px, keyboard/reduced motion, hand 12 kartu dengan tujuh pemain lain. Manual playtest minimal satu sesi per jumlah pemain, catat ketegangan, latency, mis-tap, kejelasan overlay, dan apakah layar mengganggu kontak mata. Tidak gunakan fixture/debug endpoint di production.

Deployment: uji HMR Vite, restart otomatis Go, serta akses smartphone melalui LAN menggunakan development server dan Docker Compose. Build dan jalankan image produksi secara lokal, lalu uji fallback port 8080 dan override `PORT`, `GET /health`, aset React, reload invite link, REST, dan WebSocket pada satu origin. Dengan otorisasi deployment, lakukan smoke test Render melalui HTTPS/WSS, periksa status health, dan bedakan pemulihan koneksi saat proses tetap hidup dari sesi berakhir setelah restart. Catat cold-start secara terpisah dari target latency LAN.

## 12. Delivery plan
| Milestone | Implementasi dan bukti penerimaan |
|---|---|
| **M1 · Foundation** | Fondasi Go, engine deterministik, dan unit test aturan FR-04–11. Server lokal M1 menyediakan `/healthz` sementara. |
| **M2 · Multiplayer dan transport** | Gin, `0.0.0.0:${PORT}` dengan fallback `8080`, `GET /health`, room dan session, WebSocket ping/pong, serta snapshot per pemain. Uji integrasi create/join/lobby, reconnect, replay, dan isolasi untuk FR-01–03, FR-12–13, FR-15, serta aturan FR-04–11 melalui transport. |
| **M3 · UX dan Local Development** | Home, Lobby, Gameplay, Result, serta reconnect client sesuai FR-01–14. Tambahkan Vite HMR, watcher Go, proxy REST/WS, Compose development, dan akses LAN. Buktikan kedua cara menjalankan dev dapat membuka room dan menyinkronkan snapshot dari smartphone. |
| **M4 · Hardening dan Production Deployment** | Multi-stage Dockerfile, static serving Gin, SPA fallback dan smoke test image produksi. Selesaikan dokumentasi Render Free dan jalankan checklist HTTPS/WSS sesuai otorisasi. Jalankan race test, E2E, audit payload, uji mobile, cleanup, dan playtest untuk FR-01–15. |

**Definition of Done:** seluruh FR dan skenario kritis lulus. Build, lint, dan test bersih. Privasi terverifikasi melalui inspeksi payload. Kedua mode memenuhi kriteria deployment di §11 dan dokumentasinya dapat diikuti. Keterbatasan Render Free dicatat. Scope tetap mengikuti PRD. Playtest fisik dilakukan sebelum menyatakan MVP siap dipakai. Codex tidak boleh mengklaim playtest fisik yang belum dilakukan.

## 13. Keputusan dan open items
**Disepakati:** room 2–8 pemain dan level 12 untuk semua sebagai house rules, hand terungkap saat Start Round, modal status ronde, co-located play, smartphone only, private hand + shared pile, room code, aturan permainan Quiet Deck, tanpa akun atau papan tambahan, serta Local Development melalui LAN dan Production Deployment dengan Render Free Web Service. **Usulan implementasi yang dapat direview:** host controls, tanpa ready digital, reward overlay 1,5 detik, kode enam karakter, English UI, 60 detik reconnect, 30 menit TTL, stack React/Go, target performa. Nama proyek ditetapkan sebagai Quiet Deck. Domain hosting, audio, dan hasil playtest masih terbuka untuk review. Hak penggunaan nama/visual dan kebutuhan lisensi belum diperiksa. Gunakan identitas visual, teks aturan, dan contoh kartu proyek sendiri. Evaluasi ketersediaan merek dan hak terkait sebelum distribusi.

## 14. Referensi
- [The Mind karya Wolfgang Warsch, diterbitkan oleh NSV](https://www.nsv.de/wp-content/uploads/2024/04/TheMind_GB.pdf), inspirasi desain Quiet Deck. Quiet Deck dikembangkan secara independen tanpa afiliasi dengan pencipta atau penerbitnya.
- House rules dan keputusan UX Quiet Deck dicatat dalam PRD ini.
