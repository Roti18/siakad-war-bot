package main

import (
	"fmt"

	"github.com/Roti18/siakad-war-bot/internal/browser"
	"github.com/Roti18/siakad-war-bot/internal/config"
	"github.com/Roti18/siakad-war-bot/internal/ui"
)

func main() {
	// 1. Run setup wizard if .env is not fully configured, and load env variables
	if err := config.SetupPrompt(".env"); err != nil {
		fmt.Printf("Configuration Error: %v\n", err)
		return
	}

	ui.Header("KRS WAR BOT")

	cfg := config.NewConfigManager("configs/config.json")
	if err := cfg.Load(); err != nil {
		_ = cfg.Reset()
	}

	// 5b. Pre-download Chromium browser dependencies if not cached
	ui.Header("PENGINSTALAN DEPENDENSI BROWSER")
	ui.LogInfo("Memeriksa kesiapan mesin browser (Chromium)...")
	ui.LogInfo("Mohon tunggu, proses download ini hanya satu kali saja (jika belum ada).")
	fmt.Println("")
	err := browser.PreDownloadBrowser()
	if err != nil {
		ui.LogError("Gagal menginstal dependensi browser: " + err.Error())
		ui.Footer()
		return
	}
	ui.LogSuccess("Mesin browser Chromium siap digunakan!")
	ui.Footer()

	// 6. Check Configuration and Launch Main Menu
	if len(cfg.Courses) == 0 {
		ui.Header("KONFIGURASI BOT BELUM LENGKAP")
		ui.LogWarning("Target mata kuliah Anda saat ini masih kosong.")
		if ui.PromptConfirm("Apakah Anda ingin masuk ke Menu Pengaturan sekarang?", true) {
			cfg.RunMainMenu()
		} else {
			ui.LogInfo("Konfigurasi ditunda. Keluar dari aplikasi.")
			ui.Footer()
		}
	} else {
		cfg.RunMainMenu()
	}
}
