<p align="center">
  <img src="assets/banner.png" alt="GACOR CLI untuk development Laravel dan PHP di Windows" width="100%" />
</p>

<p align="center">
  <a href="README.md">English</a> •
  <a href="README_ID.md">Bahasa Indonesia</a>
</p>

<h1 align="center">GACOR CLI</h1>

<p align="center">
  Manajer lingkungan pengembangan lokal untuk Windows dengan dukungan project Laravel. Ganti versi PHP, jalankan Nginx, kelola MySQL/MariaDB/PostgreSQL, serta siapkan domain <code>.test</code>, HTTPS, dan Composer.
</p>


<p align="center">
  <img src="https://img.shields.io/badge/language-Go-00ADD8?logo=go&logoColor=white" alt="Go" />
  <a href="https://github.com/Abduls27/Gacor-CLI/releases/latest"><img src="https://img.shields.io/github/v/release/Abduls27/Gacor-CLI" alt="Release" /></a>
  <a href="https://github.com/Abduls27/Gacor-CLI/blob/main/LICENSE"><img src="https://img.shields.io/github/license/Abduls27/Gacor-CLI" alt="License" /></a>
</p>

## 🎯 Kenapa GACOR?

- 🐘 **Multi versi PHP** — install, ganti, update, dan hapus runtime dalam hitungan detik.
- 🌐 **Nginx bawaan** — virtual host otomatis untuk tiap project Laravel (`<folder>.test`).
- 🗄️ **Bebas pilih database** — MySQL, MariaDB, atau PostgreSQL, dengan switcher yang mudah.
- 🧠 **Redis cache siap pakai** — install dan jalankan cache lokal dengan satu perintah.
- 🔐 **HTTPS lokal** — sertifikat terpercaya untuk domain `.test` via `mkcert`.
- 🎛️ **Terminal UI interaktif** — menu arrow-key, pencarian, dan dashboard status yang rapi.
- 🪶 **Binary Go yang ringan** — tanpa control panel berat, cuma tooling cepat native Windows.

---

## 📦 Instalasi

GACOR saat ini ditujukan untuk **Windows x64**. Buka PowerShell dan jalankan:

```powershell
irm https://raw.githubusercontent.com/Abduls27/Gacor-CLI/main/install.ps1 | iex
```

Installer akan:

1. Mengunduh `gacor.exe` versi terbaru ke `%USERPROFILE%\.gacor` (atau folder `GACOR_HOME`).
2. Menambahkan folder tersebut ke User `PATH`.
3. Menginstal Composer jika ada runtime PHP aktif.
4. Membuat file uninstaller.

> [!IMPORTANT]
> Buka **terminal baru** setelah instalasi, lalu jalankan `gacor`.
>
> File `uninstall.ps1` yang dibuat akan menghapus seluruh folder instalasi secara rekursif. Cadangkan konfigurasi, data database, sertifikat, dan file lain di `GACOR_HOME` sebelum menjalankannya.

> [!NOTE]
> Untuk project Laravel/PHP yang membutuhkan HTTPS, jalankan `gacor secure` setelah menambahkan folder project. Domain `.test` disiapkan saat menjalankan `gacor run`. Jika domain tersebut juga membutuhkan HTTPS, jalankan `gacor secure` terlebih dahulu.

---

## 🚀 Mulai Cepat

Perintah di bawah mengasumsikan `gacor.exe` sudah ada di `PATH`. Jika menjalankan binary langsung dari folder project, awali setiap perintah dengan `.\gacor.exe`.

```powershell
gacor php use                              # pilih & aktifkan PHP
gacor nginx use                            # pilih & aktifkan Nginx
gacor project add "C:\Users\Nama\Projects" # tambahkan folder induk project Laravel
gacor run                                  # jalankan stack
```

Opsional tambahan:

```powershell
gacor database install   # MySQL, MariaDB, atau PostgreSQL
gacor cache use          # Redis cache
gacor secure             # HTTPS untuk project yang terdeteksi
```

Lalu periksa dan kelola semuanya dengan:

```powershell
gacor status   # lihat apa yang sedang berjalan
gacor stop     # hentikan semua service
```

---

## ⚙️ Cara Kerja

GACOR mengunduh dan mengelola PHP, Nginx, serta server database opsional yang dipilih; GACOR **tidak** menginstal Laravel atau mengelola dependency project.

1. Pilih versi PHP dan Nginx sebelum menjalankan `gacor run`.
2. Kamu bisa memasang beberapa engine/versi database (misalnya MySQL dan PostgreSQL) dan mengganti database aktif dengan `gacor database use`.
3. Hanya **database aktif** yang dipakai `gacor run`, dan tiap server database dapat berisi beberapa database.
4. `gacor run` mengikuti **profile** aktif:

| Profile | Service yang dijalankan `gacor run` |
|---:|---|
| 1 | PHP dan Nginx |
| 2 | PHP, Nginx, dan database |
| 3 | PHP, Nginx, database, dan cache Redis |

Default profile adalah 1, atau 2/3 jika database/cache sudah ada di `gacor.json`. Saat pertama kali memasang database atau cache, GACOR menanyakan apakah ingin mengganti default profile.

---

## 🖥️ Akses dari Device Lain (HOST)

Jalankan project Laravel per-project pakai `php artisan serve` — gak perlu nyentuh `gacor run`.

### 1️⃣ Cari IP lokal kamu

```cmd
ipconfig | findstr /i "IPv4"
```

### 2️⃣ Jalankan Laravel

```bash
php artisan serve --host=0.0.0.0 --port=8000
```

Buka dari device lain: `http://<IP-kamu>:8000`

> 🔥 Pastikan Windows Firewall izinin inbound TCP port tersebut (profil **Private**)

### 3️⃣ (Opsional) Vite dev server

Kalau project pakai Vite, tambahin ini di `vite.config.js`:

```js
server: {
  host: '0.0.0.0',
  port: 5173,
  strictPort: true,
  origin: 'http://<IP-kamu>:5173',
  hmr: { host: '<IP-kamu>' },
  cors: true,
}
```

Lalu jalankan seperti biasa:

```bash
npm run dev
```

---

### ⚠️ Troubleshooting cepat

| Masalah | Solusi |
|---|---|
| HMR gak connect | `hmr.host` harus IP LAN, bukan `localhost` |
| Asset gagal load | Cek `public/hot` → harus isi IP LAN, bukan `localhost` |
| CORS error | Pastikan `cors: true` di config Vite |
| Gak mau ribet HMR | `npm run build` → asset dilayani langsung dari `artisan serve`, port 5173 gak perlu dibuka |

> [!NOTE]
> 💡 **Tips:** IP sering ganti? Pakai env variable, jangan hardcode:
>
> ```js
> origin: 'http://' + process.env.LAN_IP + ':5173'
> ```

---

### 📁 Pendeteksian Project Laravel

Tambahkan **folder induk** yang berisi project Laravel dengan `gacor project add`.

- Pendeteksian hanya memeriksa **folder anak langsung** dari folder induk.
- Project dikenali melalui file `artisan`.
- Pendeteksian **tidak rekursif** dan tidak mendeteksi project Laravel yang berada langsung di folder induk.
- Setiap project yang terdeteksi dilayani dari folder `public` dengan domain `<nama-folder>.test`.

> [!WARNING]
> `gacor run` membuat ulang `conf\nginx.conf` untuk versi Nginx terpilih. Perubahan manual pada file tersebut dapat tertimpa saat `gacor run` berikutnya dijalankan.

`gacor run` memperbarui Windows hosts file untuk domain `.test` yang terdeteksi dan meminta akses administrator jika diperlukan. Entri yang dikelola GACOR diberi penanda di file tersebut; menghapus atau mengganti folder project belum tentu menghapus entri lama yang ditandai.

### 🌐 Port & Binding

| Service | Port default | Binding |
|---|---:|---|
| PHP FastCGI | 9000 | `127.0.0.1` |
| Nginx HTTP | 80 | Semua interface, kecuali dibatasi Windows Firewall |
| Nginx HTTPS | 443 | Semua interface, kecuali dibatasi Windows Firewall |
| MySQL | 3306 | `127.0.0.1` |
| MariaDB | 3307 | `127.0.0.1` |
| PostgreSQL | 5432 | `127.0.0.1` |
| Redis | 6379 | `127.0.0.1` |

Port tersebut harus tersedia untuk service yang dipilih.

> [!WARNING]
> Konfigurasi Nginx yang dibuat GACOR tidak mengikat HTTP/HTTPS secara eksplisit ke loopback. Jadi, jangan menganggap web server tidak dapat diakses perangkat lain di jaringan. Sesuaikan Windows Firewall dan gunakan hanya di jaringan tepercaya.

---

## 🗂️ Struktur Folder

Secara default, konfigurasi dan runtime GACOR disimpan di `%USERPROFILE%\.gacor`. Atur environment variable `GACOR_HOME` jika ingin menggunakan folder lain.

```text
%USERPROFILE%\.gacor\
├── gacor.exe
├── gacor.json                 ← konfigurasi GACOR
├── bin\
│   ├── mkcert.exe             ← diunduh saat menjalankan `gacor secure`
│   ├── php\
│   │   └── <versi>\           ← runtime PHP
│   ├── nginx\
│   │   └── <versi>\           ← runtime dan konfigurasi Nginx
│   ├── database\
│   │   ├── mysql\<versi>\       ← binary MySQL
│   │   ├── mariadb\<versi>\     ← binary MariaDB
│   │   └── postgresql\<versi>\  ← binary PostgreSQL
│   └── cache\
│       └── redis\<versi>\     ← runtime cache Redis
├── database\                  ← konfigurasi server database yang dibuat GACOR
├── data\
│   └── database\
│       └── <engine>\<versi>\ ← data server database
├── certs\                     ← sertifikat HTTPS project
├── php.pid
├── nginx.pid
└── database.pid               ← ada saat proses database tercatat
```

Folder runtime, data, dan sertifikat dibuat sesuai fitur yang digunakan. Data database disimpan terpisah dari binary server database.

---

## 🎛️ Menu Interaktif

Jalankan `gacor` tanpa argumen untuk membuka menu interaktif.

- **Tombol panah** — navigasi
- **Enter** — memilih item atau membuka submenu
- **Esc** — kembali atau keluar
- **Kolom pencarian** — mencari perintah dengan cepat

Menu mencakup aksi PHP, Nginx, database, cache, project, dan environment — termasuk bagian cache Redis yang baru.

---

## 🧰 Perintah

### 🐘 PHP

```bash
gacor php install          # pilih versi stabil untuk diunduh
gacor php install 8.3.12   # unduh versi stabil tertentu
gacor php use              # pilih dan aktifkan versi PHP
gacor php use-pre          # unduh dan aktifkan versi pre-release PHP
gacor php check            # periksa versi terinstal dan perbarui satu versi secara interaktif
gacor php remove           # pilih versi PHP terinstal lalu hapus
```

<details>
<summary>📝 Catatan PHP</summary>

- `gacor php remove` menghapus file instalasi versi terpilih. Jika versi aktif yang dihapus, PHP dihentikan, link `current` dan field PHP aktif di `gacor.json` dibersihkan; pilih pengganti dengan `gacor php use` setelahnya.
- `gacor php use-pre` menampilkan pilihan build pre-release dari PHP QA (misalnya RC, dev, alpha, atau beta), kemudian mengunduh dan mengaktifkan versi yang dipilih. Build ini bersifat eksperimental dan mungkin tidak stabil.
- `install` hanya mengunduh versi stabil. Gunakan `use-pre` untuk memasang sekaligus mengaktifkan versi pre-release.
- `check` memperbarui maksimal satu lini `major.minor` terinstal per pemanggilan dan menghapus versi lama setelah update berhasil. PHP yang sedang berjalan harus dihentikan sebelum versi aktifnya diperbarui dengan `check`.

</details>

### 🌐 Nginx

```bash
gacor nginx install        # pilih versi untuk diunduh
gacor nginx install 1.26.3 # unduh versi tertentu
gacor nginx use            # pilih, unduh jika perlu, dan aktifkan versi Nginx
gacor nginx check          # periksa dan perbarui ke versi terbaru
gacor nginx remove         # pilih versi Nginx terinstal lalu hapus
```

`gacor nginx remove` menghapus folder instalasi versi terpilih. Jika versi aktif yang dihapus, Nginx dihentikan bila perlu dan `nginx_version` di `gacor.json` dibersihkan.

### 🗄️ Database

```bash
gacor database install      # pilih engine dan versi, lalu inisialisasi server
gacor database use          # pilih database terpasang yang aktif untuk gacor run
gacor database start        # jalankan server database aktif
gacor database status       # lihat status server aktif, host, port, dan database awal
gacor database stop         # hentikan server database aktif
gacor database show         # buka menu untuk melihat, membuat, atau menghapus database
gacor database show toko    # buat database bernama "toko"
gacor database remove       # hapus engine database terpasang beserta datanya
```

> Alias `gacor db` dapat digunakan sebagai pengganti `gacor database`.

<details>
<summary>📝 Catatan Database</summary>

- Saat instalasi, GACOR meminta nama database awal, username, dan password.
- Kamu dapat memasang beberapa engine database (misalnya MySQL dan PostgreSQL); tiap database yang dikonfigurasi menyimpan pengaturannya sendiri di `gacor.json` pada bagian `databases`, dan `active_database` menentukan database yang dipakai `gacor run`.
- Server database hanya bind ke `127.0.0.1`.
- Password **tidak disimpan**, tetapi GACOR mencatat apakah server dikonfigurasi dengan password; command database tidak meminta password administrator jika password tidak dipasang. Simpan password saat diminta karena tidak dapat dipulihkan nanti.
- Perintah `show` otomatis menjalankan server jika belum aktif. Tanpa nama, perintah ini membuka menu untuk melihat daftar, membuat, atau menghapus database. Dengan nama, perintah ini membuat database tersebut menggunakan user GACOR yang dikonfigurasi.
- Pengelolaan database melalui menu interaktif memerlukan password administrator database. Penghentian MySQL atau MariaDB juga dapat meminta password tersebut; PostgreSQL tidak memerlukannya untuk berhenti.
- GACOR menolak inisialisasi atau menjalankan database jika port yang dikonfigurasi sedang digunakan, alih-alih terhubung ke server lain pada port itu.
- Nama database dan user awal maksimal 63 karakter ASCII, harus diawali huruf atau underscore, serta hanya boleh berisi huruf, angka, dan underscore.
- `gacor database remove` menampilkan pilihan engine jika ada beberapa database terkonfigurasi, menghentikannya jika engine aktif sedang berjalan, menghapus binary, data, dan konfigurasi yang dibuat, lalu memperbarui `gacor.json`.

</details>

### 🧠 Cache

```bash
gacor cache use      # pilih, unduh jika perlu, dan aktifkan versi Redis
gacor cache start    # jalankan Redis
gacor cache status   # lihat status Redis
gacor cache stop     # hentikan Redis
gacor cache remove   # hapus cache Redis yang terpasang
```

`gacor cache remove` menghentikan Redis jika sedang berjalan, menghapus file instalasi Redis, dan membersihkan field cache di `gacor.json`.

### 📁 Project Laravel

```bash
gacor project                                  # buka menu project
gacor project add "C:\Users\Nama\Projects"     # tambahkan folder induk
gacor project change                           # ganti folder discovery
gacor project list                             # tampilkan project yang terdeteksi
```

Menu project menawarkan `add` jika belum ada folder discovery, dan `change` setelah folder ditambahkan.

### ▶️ Menjalankan Environment

```bash
gacor run          # jalankan service sesuai profile aktif
gacor profile      # pilih profile run secara interaktif
gacor profile show # tampilkan profile aktif
gacor profile use 3 # atur profile 1, 2, atau 3 langsung
gacor status       # lihat status service
gacor stop         # hentikan PHP, Nginx, dan database/cache terpilih
```

Profile yang dikonfigurasi disimpan di `gacor.json`. Jika belum diatur, GACOR memakai profile 2 saat database terkonfigurasi dan profile 3 saat Redis terkonfigurasi; selain itu memakai profile 1. Saat pertama kali memasang database atau cache Redis, GACOR menanyakan apakah ingin mengganti default profile menjadi 2 atau 3.

`gacor run` membuat konfigurasi virtual host untuk project yang ditemukan, menggunakan domain `<nama-folder-project>.test`, dan menyajikan folder `public` setiap project.

### 🔐 HTTPS

```bash
gacor secure    # siapkan sertifikat HTTPS untuk project yang ditemukan
```

`gacor secure` memasang root CA lokal mkcert, membuat sertifikat untuk project yang terdeteksi, dan membuat ulang konfigurasi Nginx agar HTTP dialihkan ke HTTPS. Setelah setup, jalankan `gacor stop` lalu `gacor run` agar Nginx menggunakan konfigurasi terbaru. Root CA dan sertifikat hanya untuk lingkungan development Windows lokal ini.

### ⚙️ Konfigurasi

```bash
gacor config    # tampilkan ringkasan konfigurasi
```

File konfigurasi secara default berada di `%USERPROFILE%\.gacor\gacor.json`, atau di folder yang ditentukan melalui environment variable `GACOR_HOME`. File ini menyimpan versi terpilih, profile run, pengaturan database/cache, folder induk project, dan default PHP.

| Default PHP | Nilai |
|---|---|
| FastCGI workers | 4 |
| Batas upload | 100M |
| Batas memory | 256M |
| Timezone | `Asia/Jakarta` |

GACOR membuat `php.ini` dari template development PHP dan tidak menimpa `php.ini` yang sudah ada.

> [!CAUTION]
> Password database memang tidak disimpan. Cadangkan `gacor.json`, folder `data`, dan sertifikat yang diperlukan sebelum memindahkan atau menghapus `GACOR_HOME`.

---

## 🏆 Perbandingan

GACOR CLI dirancang untuk developer yang ingin mengelola lingkungan pengembangan PHP langsung melalui command line (CLI).

| Fitur | GACOR CLI | Laragon | Laravel Herd | XAMPP |
|---|:---:|:---:|:---:|:---:|
| Manajemen versi PHP | ✅ | ✅ | ✅ | Manual |
| Web server | Nginx | Apache / Nginx | Nginx | Apache |
| MariaDB | ✅ | ✅ | Herd Pro | ✅ |
| MySQL | ✅ | ✅ | Herd Pro | — |
| PostgreSQL | ✅ | ✅ | Herd Pro | — |
| Redis cache | ✅ | — | Herd Pro | — |

*Ketersediaan fitur dapat berbeda tergantung edisi, konfigurasi, dan komponen yang diinstal.*

---

## 🛠️ Kredit & Binary Pihak Ketiga

GACOR adalah installer dan process manager — nggak membundel atau memodifikasi binary ini, cuma mengunduhnya dari sumber resmi masing-masing atau rilis proyek:

| Tool | Sumber | Lisensi |
|---|---|---|
| PHP | [windows.php.net](https://windows.php.net/download/) | PHP License |
| Nginx | [nginx.org](https://nginx.org/en/download.html) | BSD 2-Clause |
| mkcert | [FiloSottile/mkcert](https://github.com/FiloSottile/mkcert) | BSD 3-Clause |
| MySQL | [mysql.com](https://www.mysql.com/) | GPLv2, by Oracle |
| MariaDB | [mariadb.org](https://mariadb.org/) | GPLv2, by MariaDB Foundation |
| PostgreSQL | [postgresql.org](https://www.postgresql.org/) | PostgreSQL License |
| Redis for Windows | [redis-windows/redis-windows](https://github.com/redis-windows/redis-windows) | Apache-2.0 |

GACOR sendiri hanya mengotomasi proses download, konfigurasi, dan lifecycle management tool-tool di atas untuk kebutuhan local development PHP di Windows. Masing-masing komponen pihak ketiga tetap tunduk pada lisensinya sendiri.