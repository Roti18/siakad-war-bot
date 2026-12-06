# Overview

The SIAKAD War Bot Client is a high-performance automation tool designed to secure university classes during the competitive course registration period ("War KRS"). It automates the login and class selection process on the university's academic portal, executing actions at precisely scheduled times to ensure students get their desired courses without manual refreshing.

The project is now **free and open source (MIT)**. The license server has been shut down, so the bot runs without any license key.

# Features

- Automated browser navigation and form submission for course registration.
- Interactive terminal user interface for managing settings and target courses.
- Precision scheduling with automatic retry and standby mechanics.
- Asynchronous screenshot capturing for auditing success and failure states.
- Aggressive network asset blocking (images, CSS, media) to maximize page load speed.
- No license key, no account, no external server: everything runs locally.

# Technical Implementation

This tool functions as a standalone client communicating directly with the university portal. It does not contact any other server.

### Requirements
- Windows environment (for the pre-built executable).
- An active SIAKAD account (NIM and password).
- Internet connection. Chromium is downloaded automatically on the first run if it is not installed.

### Installation

**For General Users (Recommended):**
You do not need to build the project from source. Simply download the latest pre-compiled executable (e.g., `krs-war-bot.exe`) directly from the [Releases page](https://github.com/Roti18/siakad-war-bot/releases).

**For Developers (Manual Build):**
The project can be built into a portable executable without requiring any external dependencies using the provided PowerShell build script.

```powershell
.\build.ps1
```

This generates `krs-war-bot.exe` in the root directory.

### Windows Security / Antivirus Warning

Because this project is distributed as a pre-compiled Windows executable, Windows Defender, SmartScreen, or another antivirus product may occasionally display a warning for a newly published or less-recognized executable.

#### If Windows shows "Windows protected your PC"

When launching the executable, Windows may display a blue **"Windows protected your PC"** SmartScreen window.

If you downloaded the executable from the official [GitHub Releases](https://github.com/Roti18/siakad-war-bot/releases) page and have verified that it is the intended release:

1. Click **More info**.
2. Review the application information shown by Windows.
3. Click **Run anyway** to launch the executable.

This warning can occur because the executable is new, has limited reputation with Microsoft SmartScreen, or is not signed with a widely recognized code-signing certificate. It does **not necessarily mean that the executable contains a virus**.

#### If an antivirus detects or quarantines the executable

If your antivirus explicitly reports the file as **malware, a virus, Trojan, or another specific threat**, do **not** blindly bypass the detection.

First verify that the executable came from the official release and that you have the expected version. Since the project is open source, you can also build the executable yourself from source with `.\build.ps1`. If the detection persists, open an issue on the [GitHub repository](https://github.com/Roti18/siakad-war-bot/issues).

> Important: Do not disable Windows Defender, SmartScreen, or your antivirus globally. The More info → Run anyway procedure above applies specifically to the Windows SmartScreen "Windows protected your PC" warning for a trusted release.


### Configuration
Configuration is split between environment variables and a JSON file. Both can be edited from the in-app menu, so manual editing is optional.

**Environment variables** are stored in a `.env` file at the root:
```env
BASE_URL=https://siakad.trunojoyo.ac.id/
NIM=1234567890
PASSWORD=your_siakad_password
```

**Configuration files** (`configs/config.json`) manage the operational behavior, including browser settings, scheduling, and target courses:
```json
{
  "browser": {
    "headless": false,
    "block_images": true,
    "block_css": true
  },
  "schedule": {
    "time": "22:00",
    "retry_delay_seconds": 0.5
  },
  "courses": [
    {
      "nama": "Pengembangan Sistem Berbasis Framework",
      "kelas": "IF 4A"
    }
  ]
}
```

### Database setup
The client does not use a database. All settings live in `.env` and `configs/config.json` on the user's machine.

### How to run the project

**For General Users:**
Double-click the downloaded `krs-war-bot.exe`. An interactive terminal menu will appear, allowing you to easily input your credentials, configure target courses, and start the bot without needing to touch any code or manually edit files.

**For Developers:**
You can run the compiled binary directly from the terminal or execute the source code via Go:

```bash
go run cmd/bot/main.go
```

### Example Session

```shell
go run cmd/bot/main.go

[=== KRS WAR BOT ===]

[=== PENGINSTALAN DEPENDENSI BROWSER ===]
[INFO]    Memeriksa kesiapan mesin browser (Chromium)...
[INFO]    Mohon tunggu, proses download ini hanya satu kali saja (jika belum ada).

[SUCCESS] Mesin browser Chromium siap digunakan!

[=== KRS WAR BOT CLIENT - MENU UTAMA ===]
[INFO]    Pilih opsi menu di bawah ini:
  • [1] Mulai KRS War (Start)
  • [2] Konfigurasi Browser (Headless, Block Assets)
  • [3] Atur Target Mata Kuliah (Courses)
  • [4] Konfigurasi Jadwal & Percobaan (Schedule)
  • [5] Konfigurasi Akun (.env)
  • [6] Lihat Pengaturan Saat Ini
  • [7] Keluar (Exit)
[INPUT] Pilih menu (1-7) (1): 4

[=== KONFIGURASI JADWAL ===]
[INPUT] Waktu KRS Aktif (HH:MM:SS) (06:00):
[INPUT] Tanggal KRS Aktif (YYYY-MM-DD, kosongkan jika hari ini) (2026-08-11):
[INPUT] Maksimal Percobaan Ulang (Max Retry, ketik 0 untuk Unlimited) (0):
[SUCCESS] Konfigurasi jadwal berhasil disimpan ke config.json!

[=== KRS WAR BOT CLIENT - MENU UTAMA ===]
[INFO]    Pilih opsi menu di bawah ini:
  • [1] Mulai KRS War (Start)
  • [2] Konfigurasi Browser (Headless, Block Assets)
  • [3] Atur Target Mata Kuliah (Courses)
  • [4] Konfigurasi Jadwal & Percobaan (Schedule)
  • [5] Konfigurasi Akun (.env)
  • [6] Lihat Pengaturan Saat Ini
  • [7] Keluar (Exit)
[INPUT] Pilih menu (1-7) (1): 2

[=== KONFIGURASI BROWSER ===]
[INPUT] Jalankan Browser tanpa tampilan (Headless)? [Y/n]: n
[INPUT] Lebar Browser (Width) (1920):
[INPUT] Tinggi Browser (Height) (1080):
[INPUT] Blokir Gambar (Menghemat Kuota & RAM)? [Y/n]:
[INPUT] Blokir CSS Styles (Sangat direkomendasikan agar cepat)? [Y/n]:
[INPUT] Blokir Fonts? [Y/n]:
[INPUT] Blokir Video/Audio? [Y/n]:
[SUCCESS] Konfigurasi browser berhasil disimpan ke config.json!

[=== KRS WAR BOT CLIENT - MENU UTAMA ===]
[INFO]    Pilih opsi menu di bawah ini:
  • [1] Mulai KRS War (Start)
  • [2] Konfigurasi Browser (Headless, Block Assets)
  • [3] Atur Target Mata Kuliah (Courses)
  • [4] Konfigurasi Jadwal & Percobaan (Schedule)
  • [5] Konfigurasi Akun (.env)
  • [6] Lihat Pengaturan Saat Ini
  • [7] Keluar (Exit)
[INPUT] Pilih menu (1-7) (1):

[=== MULAI KRS WAR ===]
[SUCCESS] Mata kuliah target terkonfigurasi. Memulai engine KRS War...
[INFO]    Mencari kelas untuk 8 mata kuliah...
[INFO]    Menginisialisasi Screenshot Service...
[INFO]    Membuka browser Chromium (Headless: false)...
[INFO]    Menghubungi website: https://siakad.trunojoyo.ac.id/index.php ...
[INFO]    Halaman login berhasil dimuat. Menyiapkan autentikasi...
[INFO]    Menekan tombol login...
[INFO]    Mengirim data masuk... Menunggu konfirmasi login...
[SUCCESS] Login Berhasil! (Portal Tanpa Frame)
[INFO]    Waktu target (2026-08-11 06:00:00) sudah tiba/terlewat. Memulai eksekusi...
[INFO]    Mengakses menu Kartu Rencana Studi...
[INFO]    [07:54:26] Tombol 'Tambah' belum aktif (Percobaan 1). Menunggu...
[SUCCESS] Tombol 'Tambah' ditemukan! Menunggu halaman stabil...
[INFO]    Mengklik tombol 'Tambah'...

[WAR #1] Percobaan Ke-1 (Target: 8 matkul)
  ├── [TARGET] Mata Kuliah SEDANG DIPERJUANGKAN (8):
  │   ├── [TARGET] Sistem Terdistribusi (IF 5C)
  │   ├── [TARGET] Basis Data 1 (IF 3E)
  │   ├── [TARGET] Pemrograman Berorientasi Obyek (IF 7B)
  │   ├── [TARGET] Pemrograman Dekstop (IF 7A)
  │   ├── [TARGET] Pembelajaran Mesin (IF 5C)
  │   ├── [TARGET] Proyek Sain Data (IF 5C)
  │   ├── [TARGET] Metodologi Penelitian (IF 5F)
  │   ├── [TARGET] Pengolahan Citra (IF 7A)
  ├── [CENTANG] Berhasil dicentang: Basis Data 1 (IF 3E)
  ├── [CENTANG] Berhasil dicentang: Pemrograman Dekstop (IF 7A)
  ├── [CENTANG] Berhasil dicentang: Pemrograman Berorientasi Obyek (IF 7B)
  ├── [CENTANG] Berhasil dicentang: Sistem Terdistribusi (IF 5C)
  ├── [CENTANG] Berhasil dicentang: Pembelajaran Mesin (IF 5C)
  ├── [CENTANG] Berhasil dicentang: Proyek Sain Data (IF 5C)
  ├── [CENTANG] Berhasil dicentang: Metodologi Penelitian (IF 5F)
  ├── [CENTANG] Berhasil dicentang: Pengolahan Citra (IF 7A)
  ├── [SUBMIT] Mengirim 8 mata kuliah target ke server SIAKAD...
  ├── [WAIT] Menunggu respon konfirmasi server (Maksimal 900s)...
  ├── [ANALISIS] Halaman 'Hasil Tambah KRS' diterima! Membedah status matkul...
  │   ├── [GAGAL] Sistem Terdistribusi (IF 5C) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Basis Data 1 (IF 3E) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Pemrograman Berorientasi Obyek (IF 7B) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Pemrograman Dekstop (IF 7A) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Pembelajaran Mesin (IF 5C) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Proyek Sain Data (IF 5C) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Metodologi Penelitian (IF 5F) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  │   ├── [GAGAL] Pengolahan Citra (IF 7A) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)
  └── [RETRY] 8 matkul belum berhasil. Menyiapkan retry kilat...
[INFO]    Mengakses menu Kartu Rencana Studi...

[WAR #2] Percobaan Ke-2 (Target: 8 matkul)
  ├── [TARGET] Mata Kuliah SEDANG DIPERJUANGKAN (8):
  │   ├── [TARGET] Sistem Terdistribusi (IF 5C)
  │   ├── [TARGET] Basis Data 1 (IF 3E)
  │   ├── [TARGET] Pemrograman Berorientasi Obyek (IF 7B)
  │   ├── [TARGET] Pemrograman Dekstop (IF 7A)
  │   ├── [TARGET] Pembelajaran Mesin (IF 5C)
  │   ├── [TARGET] Proyek Sain Data (IF 5C)
  │   ├── [TARGET] Metodologi Penelitian (IF 5F)
  │   ├── [TARGET] Pengolahan Citra (IF 7A)
  ├── [WARN] Tabel mata kuliah belum muncul. Re-navigasi...
[INFO]    Re-navigasi ke halaman pemilihan kelas...
[INFO]    Tombol 'Tambah' diklik ulang untuk membuka Halaman Pemilihan Kelas...

[WAR #3] Percobaan Ke-3 (Target: 8 matkul)
  ├── [TARGET] Mata Kuliah SEDANG DIPERJUANGKAN (8):
  │   ├── [TARGET] Sistem Terdistribusi (IF 5C)
  │   ├── [TARGET] Basis Data 1 (IF 3E)
  │   ├── [TARGET] Pemrograman Berorientasi Obyek (IF 7B)
  │   ├── [TARGET] Pemrograman Dekstop (IF 7A)
  │   ├── [TARGET] Pembelajaran Mesin (IF 5C)
  │   ├── [TARGET] Proyek Sain Data (IF 5C)
  │   ├── [TARGET] Metodologi Penelitian (IF 5F)
  │   ├── [TARGET] Pengolahan Citra (IF 7A)
  ├── [CENTANG] Berhasil dicentang: Basis Data 1 (IF 3E)
  ├── [CENTANG] Berhasil dicentang: Pemrograman Dekstop (IF 7A)
  ├── [CENTANG] Berhasil dicentang: Pemrograman Berorientasi Obyek (IF 7B)
  ├── [CENTANG] Berhasil dicentang: Sistem Terdistribusi (IF 5C)
  ├── [CENTANG] Berhasil dicentang: Pembelajaran Mesin (IF 5C)
  ├── [CENTANG] Berhasil dicentang: Proyek Sain Data (IF 5C)
  ├── [CENTANG] Berhasil dicentang: Metodologi Penelitian (IF 5F)
  ├── [CENTANG] Berhasil dicentang: Pengolahan Citra (IF 7A)
  ├── [SUBMIT] Mengirim 8 mata kuliah target ke server SIAKAD...
  ├── [WAIT] Menunggu respon konfirmasi server (Maksimal 900s)...
  ├── [ANALISIS] Halaman 'Hasil Tambah KRS' diterima! Membedah status matkul...
  │   ├── [SUKSES] Sistem Terdistribusi (IF 5C) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Basis Data 1 (IF 3E) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Pemrograman Berorientasi Obyek (IF 7B) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Pemrograman Dekstop (IF 7A) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Pembelajaran Mesin (IF 5C) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Proyek Sain Data (IF 5C) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Metodologi Penelitian (IF 5F) -> Berhasil masuk KRS!
  │   ├── [SUKSES] Pengolahan Citra (IF 7A) -> Berhasil masuk KRS!
  └── [SUKSES] SEMUA mata kuliah target berhasil diambil!
[SUCCESS] WAR SELESAI: Seluruh mata kuliah target sukses terdaftar di SIAKAD.
[SUCCESS] Proses war selesai. Browser dibiarkan standby untuk verifikasi manual.
[INFO]    Membuka folder hasil tangkapan layar (warResult)...
[INPUT] Tekan Enter jika sudah selesai untuk menutup browser:

[=== KRS WAR BOT CLIENT - MENU UTAMA ===]
[INFO]    Pilih opsi menu di bawah ini:
  • [1] Mulai KRS War (Start)
  • [2] Konfigurasi Browser (Headless, Block Assets)
  • [3] Atur Target Mata Kuliah (Courses)
  • [4] Konfigurasi Jadwal & Percobaan (Schedule)
  • [5] Konfigurasi Akun (.env)
  • [6] Lihat Pengaturan Saat Ini
  • [7] Keluar (Exit)
[INPUT] Pilih menu (1-7) (1): 7

[=== KELUAR APLIKASI ===]
[INFO]    Terima kasih telah menggunakan KRS War Bot!
```

### warResult/success

![war_success_attempt_3_n-190aee07](https://porto.rynds.my.id/projects/siakad-war-bot/war_success_attempt_3_n-190aee07-original.png)
 

### Main workflow
1. **Initialization**: The bot verifies the `.env` file (running a setup wizard if it is incomplete) and reads `config.json`.
2. **Configuration UI**: The user is presented with a terminal menu to adjust courses or timing.
3. **Standby**: The bot waits idly until the target schedule time approaches.
4. **Execution**: A Chromium instance is launched via Go-Rod. It navigates to the portal, blocks unnecessary assets, logs in, selects the predefined courses, and submits the form.
5. **Auditing**: Success or failure screenshots are captured asynchronously and saved to the `warResult/` directory.

### Important usage notes
- No license key is required. The bot is free to use, fork, and modify under the MIT license.
- If Chromium is not detected on the machine, the bot will automatically download the necessary binaries on the first run.
- Ensure the target courses match the exact spelling found on the academic portal.
- Your NIM and password are stored only in the local `.env` file. Never commit or share that file.

# Development

The bot is developed entirely in **Golang** to leverage its concurrency model and ease of distributing single binary executables. 

- **Go-Rod**: Used as the primary web automation driver. It communicates with Chromium via the Chrome DevTools Protocol (CDP) and allows for fine-grained control over browser behavior, which is critical for bypassing client-side bottlenecks.
- **Bubble Tea (Charmbracelet)**: Powers the terminal user interface (TUI). It provides an interactive, state-driven CLI experience for users to manage their configurations without needing a web dashboard.
- **Project Structure**: Organized using standard Go project layouts. 
  - `cmd/bot/` contains the main entry point.
  - `internal/browser/` manages Go-Rod and the Chromium lifecycle.
  - `internal/config/` handles `.env`, `config.json`, and the settings menu.
  - `internal/ui/` handles the terminal rendering logic.

### Roadmap
- Reverse engineer the SIAKAD endpoints so KRS can be submitted through direct HTTP requests instead of a full browser, for much faster submissions.
- Reuse a session from a manual browser login, so accounts with 2FA work without storing the password.
- Live testing during the next KRS period.

# Highlights

**Network Asset Hijacking**  
To ensure the absolute fastest response time during heavy server load, the Go-Rod driver implements CDP request interception. It actively intercepts and blocks CSS, fonts, and media files at the network level, drastically reducing the page payload and rendering time.

**Asynchronous Screenshot Service**  
Taking a screenshot of the browser state usually blocks the execution thread, which is detrimental when milliseconds matter. The bot solves this by implementing an asynchronous screenshot worker. When a critical action occurs, the browser captures the frame and passes the data to a background Goroutine to save it to disk (`warResult/success` or `warResult/failed`), allowing the main bot loop to continue unhindered.

**Fully Local & Open Source**  
Earlier versions verified a hardware-bound license against a central server. That server has been shut down and the licensing code removed: the bot now runs entirely on the user's machine and the full source is available under the MIT license.
