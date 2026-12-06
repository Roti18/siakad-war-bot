# Bot War KRS Trunojoyo

Bot otomatis untuk war KRS di SIAKAD Trunojoyo. Dibuat dengan Go + Go-Rod.

Open source (MIT), tanpa lisensi, bebas dipakai dan di-fork.

## Cara Pakai

1. Download `krs-war-bot.exe` dari [Releases](https://github.com/Roti18/siakad-war-bot/releases).
2. Jalankan, lalu isi NIM dan password SIAKAD.
3. Tambah mata kuliah target dan jadwal war lewat menu.
4. Mulai war. Screenshot hasilnya tersimpan di `warResult/`.

## Build Sendiri

```bash
go run cmd/bot/main.go   # jalankan langsung
.\build.ps1              # build jadi krs-war-bot.exe
```

## Konfigurasi

Biasanya cukup lewat menu di aplikasi. Kalau mau edit manual:

- `.env` berisi `BASE_URL`, `NIM`, dan `PASSWORD`. Contohnya ada di `.env.example`.
- `configs/config.json` berisi mata kuliah target, jadwal, dan pengaturan browser. Contohnya ada di `configs/config.example.json`.

Nama mata kuliah harus sama persis dengan yang tertulis di SIAKAD.
