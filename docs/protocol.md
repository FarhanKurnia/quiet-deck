# Kontrak server

[PRD Quiet Deck](PRD.md) menetapkan perilaku produk. Label **Sync Token** di UI merujuk ke field `stars`, aksi `use_star`, outcome `STAR_USED`, reward `STAR`, dan error `NO_STARS` dalam kontrak. `GET /health` adalah endpoint health sejak M2.

## Batas engine dan room

Satu room memiliki satu instance game aktif. Mutex per room menyerialisasi aksi, pembacaan, perubahan koneksi, dan timer. Urutan masuk bagian terserialisasi menentukan hasil aksi hampir simultan. Room memvalidasi sesi serta status koneksi, lalu meneruskan aksi ke engine. Engine memverifikasi pemain, hak host, `gameId`, `phaseId`, fase, dan aturan kartu. `phaseId` berupa bilangan yang meningkat setiap transisi dan tetap sama selama play biasa. Dalam event timer level, room memverifikasi `gameId` sebelum memanggil `Advance(phaseId)`. Engine memeriksa fase sebelum deal.

Saat disconnect, room menyimpan deadline per pemain dan sisa durasi ringkasan level. Engine menyimpan fase sebelumnya dan mempertahankan hand, pile, resource, dan hasil level. Setelah semua pemain kembali, engine memulihkan fase sebelumnya, atau masuk `PAUSED` jika sebelumnya `PLAYING`. Room menjadwalkan ulang sisa ringkasan jika fase yang dipulihkan adalah `LEVEL_CLEAR`.

Grace sesi adalah 60 detik, termasuk setelah sesi diterbitkan sebelum socket pertama terpasang. Ringkasan level berlangsung 1,5 detik. Expiry lobby atau terminal default 30 menit. Host aktif dipertahankan selama grace. Setelah host keluar permanen di lobby atau game berakhir, prioritas suksesi mengikuti urutan join pemain connected. Play Again mempertahankan kode dan batas delapan pemain dengan anggota yang masih connected. Lobby kembali menerima join sampai start berikutnya.

`ViewFor(playerID)` menghasilkan salinan data game berisi hand pemain tersebut, jumlah kartu pemain lain, kondisi pile, dan outcome yang sudah dibuka. Transport membentuk DTO sendiri dengan metadata room dan mengambil `playerID` dari sesi yang sudah diautentikasi.

## HTTP

| Method dan path | Request | Hasil |
|---|---|---|
| `GET /health` | — | `200 OK` saat instance siap menerima trafik |
| `POST /api/rooms` | `{nickname}` | `{roomCode, playerId}` dan session cookie |
| `POST /api/rooms/{code}/join` | `{nickname}` | `{roomCode, playerId}` dan session cookie |
| `GET /ws/{code}` | WebSocket upgrade | Socket terikat sesi room |

Transport memakai cookie sesi `room_session` dengan `HttpOnly` dan `SameSite=Strict` yang dibatasi ke `/ws/{code}`, dengan `Secure` untuk produksi. Gunakan kode kanonis huruf kapital dari respons HTTP saat membuka socket agar browser mengirim cookie. Origin dan sesi diverifikasi sebelum snapshot pertama. Validasi Origin memakai skema, host, dan port dari origin browser yang dikonfigurasi, termasuk ketika koneksi diteruskan oleh Vite atau Render. Invite link hanya berisi kode room.

Respons error HTTP berbentuk `{"code":"..."}`. Create berhasil mengembalikan `201`, dan join berhasil mengembalikan `200`. Join room penuh, aktif, atau nickname yang sudah dipakai mengembalikan `409` dengan `ROOM_FULL`, `GAME_ACTIVE`, atau `NICKNAME_TAKEN`. Limit create dan join dihitung per alamat peer langsung dengan batas 180 request per menit. Jika memakai reverse proxy, client yang terlihat berasal dari peer yang sama berbagi limit tersebut.

## WebSocket

Setiap mutasi menyertakan `type` dan `actionId`. Server mengambil identitas pengirim dari sesi.

| Client action | Field tambahan |
|---|---|
| `start_game`, `leave_room` | — |
| `start_round`, `request_refocus`, `resume_round` | `gameId`, `phaseId` |
| `play_card` | `gameId`, `phaseId`, `payload.card` |
| `use_star` | `gameId`, `phaseId`, `payload.confirmed: true` |
| `play_again` | `gameId` |

Host dapat mengirim `start_game` di lobby dengan minimal dua anggota yang semuanya terhubung. Roster dikunci saat start. Snapshot melaporkan `capacity: 8` dan game aktif memakai `maxLevel: 12`.

Server mengirim `{"type":"snapshot","snapshot":{...}}` per penerima saat connect, reconnect, dan setelah perubahan state. `stateVersion` meningkat per room. Server mengirim `ack` atau `error` hanya ke pengirim dengan `actionId` untuk korelasi. `ack` membawa `stateVersion` dan `error` membawa `code`. Retry payload yang sama dalam cache 128 hasil per sesi mengembalikan hasil sebelumnya. Menggunakan ID yang sama untuk payload berbeda menghasilkan `INVALID_INPUT`. Batas aksi adalah 24 pesan per detik per sesi. Snapshot memuat metadata room, status pemain, jumlah kartu, pile top dan count, resource, fase, level, serta outcome publik, dengan tambahan `selfId` dan `ownHand` milik penerima. Pile kosong direpresentasikan dengan `pileTop: null`.

Saat PREPARING, server sudah menyiapkan hand dan mengirim jumlah kartu. `ownHand` tetap `[]` sampai Start Round berhasil dan server mengirim snapshot PLAYING. Putus koneksi, reconnect, atau abort sebelum start tidak membuka hand. Setelah start, snapshot reconnect tetap memuat hand milik penerima.

Heartbeat memakai WebSocket control frames. Server mengirim ping setiap 20 detik, browser membalas pong, dan server menutup koneksi yang melewati pong deadline 45 detik. Disconnect diproses dalam serialisasi room dan hanya berlaku untuk attachment aktif. Antrean outbound dibatasi 32 pesan per socket. Client reconnect dengan exponential backoff dan jitter lalu menunggu snapshot baru sebelum mengaktifkan kontrol yang diizinkan pada fase tersebut.

Invite link memakai `/?room={code}` agar Home mengisi form join. Sesudah create atau join, browser membuka `/room/{code}` agar reload menyambung lagi dengan cookie yang sama. Client mengunci aksi selama menunggu ACK dan snapshot yang memenuhi `stateVersion` pada ACK. Setelah reconnect, snapshot server menyelesaikan ketidakpastian aksi sebelumnya. Client meminta input pemain lagi bila ingin mengirim aksi baru.

- `4001 SESSION_EXPIRED` mengakhiri retry. Sesi yang tidak valid saat upgrade menerima `{"type":"session_error","code":"UNAUTHORIZED"}` sebelum close.
- `4002 SESSION_REPLACED` menutup socket lama. Tab lama berhenti retry.
- `4003 LEFT_ROOM` menutup koneksi setelah receipt leave.
- `1013 SLOW_CLIENT` menutup koneksi yang tertinggal. Sesi dapat reconnect selama grace masih berlaku.
