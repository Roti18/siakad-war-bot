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

## Progress

Sudah:

- [x] Login otomatis dan ambil mata kuliah lewat browser (Go-Rod + Chromium)
- [x] Jadwal war, standby, dan retry otomatis
- [x] Screenshot hasil sukses/gagal
- [x] Server lisensi dihapus, sekarang open source

Soon:

- [ ] Reverse engineer API SIAKAD: login, ambil daftar kelas, lalu submit KRS langsung lewat HTTP tanpa browser (jauh lebih cepat)
- [ ] Login manual di browser lalu bot memakai session/cookie-nya (aman untuk akun yang memakai 2FA, password tidak disimpan)
- [ ] Tes langsung di periode KRS berikutnya
