# Black-box test cases

## Baseline PRD 1.1

Pengguna melaporkan telah menjalankan seluruh checklist lokal berikut pada build dengan aturan 2–4 pemain. Perangkat, ukuran grup per sesi, dan hasil per langkah belum dirinci.

| ID | PRD | Langkah uji | Hasil yang diharapkan |
|---|---|---|---|
| BB-01 | FR-01–03 | Buat room 2 pemain. Buka invite link di perangkat kedua. Coba nickname yang sama dengan kapitalisasi berbeda, lalu join dengan nama unik. | Nama duplikat ditolak. Roster tersinkron. Hanya host bisa memulai setelah kedua pemain terhubung. |
| BB-02 | FR-04–06, FR-15 | Mulai game. Coba tap kartu sebelum `Start Round`, lalu mainkan kartu terendah setelah ronde dimulai. Bandingkan kedua layar. | Tiap pemain punya satu kartu berbeda. Termasuk host, tiap pemain hanya melihat angka kartunya sendiri. Kartu terkunci sebelum ronde dimulai. Pile top sama setelah aksi valid. |
| BB-03 | FR-09, FR-12 | Member minta `Refocus`. Host lanjutkan ronde, lalu member refresh saat ronde aktif. | Kartu terkunci saat pause. Identitas dan hand pulih tanpa slot tambahan. Host bisa melanjutkan setelah semua tersambung. |
| BB-04 | FR-08 | Saat ronde aktif, buka `Use Star`, batalkan, lalu buka lagi dan konfirmasi. Sisakan setidaknya satu kartu setelah discard. | Cancel tidak mengubah state. Konfirmasi memakai satu bintang dan membuang satu kartu minimum dari setiap hand berisi kartu. Pile top tetap. |
| BB-05 | FR-07 | Dengan nyawa dan kartu tersisa, mainkan kartu minimum pribadi yang lebih tinggi dari setidaknya satu kartu milik pemain lain. | Tepat satu nyawa berkurang. Semua kartu yang lebih rendah masuk discard. Kartu yang dimainkan tetap di pile, lalu ronde dijeda untuk refocus. |

## Regresi PRD 1.2 untuk house rules

Jalankan kembali BB-01–05 dengan aturan baru. Pada build Quiet Deck terbaru, tombol `Pause` dan `Use Sync Token` menggantikan label `Refocus` dan `Use Star` pada baseline. Di BB-01, buat room tanpa pemilih kapasitas dan cek transisi dari satu ke dua pemain sebelum start. Kasus berikut menunggu pengujian manual di build terbaru.

| ID | PRD | Langkah uji | Hasil yang diharapkan |
|---|---|---|---|
| BB-06 | FR-01–03 | Buat room dan coba start saat sendiri. Ulangi dengan roster 2, 5, dan 8. Coba start ketika satu anggota lobby offline. | Tidak ada pemilih kapasitas. Hitungan memakai batas delapan. Start aktif hanya untuk host, dengan minimal dua anggota dan semua terhubung. |
| BB-07 | FR-02, FR-12 | Isi roster dengan delapan pemain. Dari sesi terpisah coba join. Mulai game dan refresh dari satu perangkat yang sudah terdaftar. | Pemain kesembilan melihat pesan room penuh. Pemain terdaftar bisa reload dan kembali dengan identitas serta hand yang sama. |
| BB-08 | FR-02, FR-13 | Mulai game dengan dua pemain dan coba join dari sesi baru. Setelah game berakhir, pilih `Play Again`, tambah anggota di lobby, lalu mulai lagi. | Join ketika game aktif ditolak meski masih ada slot. Kode room tetap. Game baru memakai roster yang baru, dengan nyawa awal sesuai jumlah pemain hingga maksimum 5 dan satu sync token. |
| BB-09 | FR-04, FR-10–11, FR-15 | Mainkan hingga level 12. Dalam sesi uji khusus delapan pemain, bandingkan hand secara terpisah saat deal level 12. Selesaikan level dengan nyawa tersisa. | Level maksimum 12. Tiap hand berisi 12 angka unik, dengan 96 angka berbeda di gabungan hand. Uji dengan membandingkan delapan layar secara fisik. Setiap layar tetap hanya menunjukkan hand pemiliknya. Semua pemain melihat `Victory`. |
| BB-10 | FR-14 | Cek lobby delapan pemain dan gameplay dengan hand 12 kartu pada viewport 320–430 px. Coba nickname 20 karakter dan scroll hingga aksi terakhir. | Halaman tidak meluber horizontal. Jumlah kartu dan status setiap pemain terbaca. Kartu minimum dan kontrol tetap dapat dijangkau. |

Untuk playtest fisik, catat ukuran grup, perangkat, latency yang dirasakan, mis-tap, kejelasan status, dan pengaruh layout pada interaksi tatap muka.

## Regresi PRD 1.3 untuk buka kartu dan overlay

| ID | PRD | Langkah uji | Hasil yang diharapkan |
|---|---|---|---|
| BB-11 | FR-04–06, FR-12, FR-14 | Mulai game di dua HP. Buka kembali halaman member sebelum ronde dimulai. Host tekan `Start Round` dari viewport kecil. Ulangi saat pindah level. | Semua melihat `Get ready` dengan latar buram dan tanpa angka kartu. Tombol host terlihat langsung. Setelah start, setiap hand muncul dan kartu minimum bisa dimainkan. Reload sebelum start tidak boleh mengungkap hand. |
| BB-12 | FR-07–09, FR-14 | Picu `Pause`, mistake, dan `Use Sync Token` pada kondisi yang menyisakan kartu. Untuk mistake, picu banyak discard saat uji. | Semua HP menampilkan modal sesuai hasil. Mistake menunjukkan −1 Life dan kartu yang dimainkan. Penggunaan token menampilkan −1 Sync Token. Daftar discard bisa digulir tanpa menyingkirkan `Resume`. Hanya host bisa melanjutkan. |
| BB-13 | FR-07–08, FR-10–11 | Picu mistake atau penggunaan sync token saat aksi itu juga menyelesaikan level atau game. | Detail aksi muncul bersama ringkasan level atau hasil akhir. Prioritas Game Over dan pemberian reward mengikuti PRD. |
| BB-14 | FR-05, FR-09, FR-12, FR-14 | Putuskan koneksi sebelum start, atau saat modal pause aktif. Buka lagi setelah reconnect. Ulangi dengan reduced motion. | Connection Lost menggantikan modal sementara. Modal sesuai fase kembali setelah reconnect. Preferensi reduced motion meminimalkan animasi masuk. |

Saat playtest, catat apakah membuka kartu bersama memberi cukup waktu bagi pemain untuk memahami hand besar.
