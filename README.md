# Bot War KRS Trunojoyo

Bot **War KRS** untuk SIAKAD Trunojoyo, berbasis **Golang & Go-Rod**.

**Portable (.exe)** satu file, tanpa dependencies.

---

**LISENSI - WAJIB DAFTAR**

Bot ini berlisensi. Untuk aktivasi lisensi dan mulai war KRS hubungi:

[![Telegram](https://img.shields.io/badge/-Telegram-2CA5E0?style=flat-square&logo=telegram&logoColor=white)](https://t.me/Sincan1805)
[![Email](https://img.shields.io/badge/-Email-D14836?style=flat-square&logo=gmail&logoColor=white)](mailto:akuronif@gmail.com)

---

Struktur dipisahkan secara independen dari Backend Server untuk menjaga arsitektur modular, modularitas, keamanan kredensial, dan performa tinggi.

---

## Struktur Folder Client

```text
client/
├── cmd/
│   └── bot/                  # Entrypoint utama bot (main.go)
├── configs/
│   └── config.json           # File konfigurasi utama bot (browser, target matkul, dll)
└── internal/
    ├── browser/              # Driver otomasi browser (Rod) & Screenshot Service
    ├── config/               # Manager konfigurasi JSON
    ├── domain/               # Deklarasi interface dan model entitas
    └── security/             # Device Fingerprint & OS-level Secret Store
```

---

## Cara Setup & Konfigurasi

### 1. File Konfigurasi (`client/configs/config.json`)

Sesuaikan parameter browser, jadwal standby, dan daftar mata kuliah target di dalam `client/configs/config.json`.

Contoh isi konfigurasi:

```json
{
  "browser": {
    "headless": false,
    "width": 1920,
    "height": 1080,
    "block_images": true,
    "block_css": true,
    "block_fonts": true,
    "block_media": true
  },
  "schedule": {
    "time": "09:00:00",
    "retry_delay_seconds": 0.5,
    "max_retry": 100
  },
  "screenshot": {
    "enable": true,
    "save_directory": "warResult"
  },
  "courses": [
    {
      "nama": "Pengembangan Sistem Berbasis Framework",
      "kelas": "IF 4A"
    }
  ]
}
```

### 2. Kredensial Pengguna (`.env`)

Untuk keamanan, kredensial sensitif disimpan pada file `.env` di root folder project (searah dengan `go.work`):

```env
BASE_URL=https://siakad.xxxxx.ac.id/
NIM=1234567890
PASSWORD=password_siakad_kamu
```

---

## Sistem Screenshot (warResult)

Aplikasi client ini mengimplementasikan **`AsyncScreenshotService`** secara asinkron menggunakan goroutine worker pool:

1. **Asinkron & Non-Blocking**: Proses penangkapan layar dan penulisan file gambar tidak mengganggu proses "war" utama, sehingga bot tetap berjalan secepat mungkin tanpa delay I/O disk.
2. **Penyimpanan**: Hasil screenshot akan disimpan secara otomatis pada folder `warResult/` dengan subfolder:
   - `warResult/success/` - Saat mata kuliah target berhasil dicentang dan disubmit.
   - `warResult/failed/` - Saat terjadi error sistem, timeout, atau kegagalan transaksi war.

---

## Cara Menjalankan

Jalankan perintah berikut di root folder repository:

```bash
# Menjalankan bot client
go run cmd/bot/main.go
```

Atau build menjadi satu file executable portable:

```powershell
.\build.ps1
# menghasilkan krs-war-bot.exe (tanpa dependencies)
```

> **PENTING**: Sebelum menjalankan bot, pastikan Anda sudah memiliki **lisensi**, daftar via https://t.me/Sincan1805.
