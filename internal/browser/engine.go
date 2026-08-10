package browser

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Roti18/siakad-war-bot/internal/domain"
	"github.com/Roti18/siakad-war-bot/internal/ui"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// getActivePage returns the frame page context if it exists, otherwise the main page
func getActivePage(page *rod.Page, name string) *rod.Page {
	el, err := page.Timeout(500 * time.Millisecond).Element(fmt.Sprintf("frame[name='%s'], iframe[name='%s']", name, name))
	if err == nil && el != nil {
		framePage, err := el.Frame()
		if err == nil && framePage != nil {
			return framePage
		}
	}
	return page
}

// reloadFrame reloads the active frame in place. Reloading the top-level page only
// re-navigates the frameset, which resets every iframe back to its dashboard
// default and loses the KRS page.
func reloadFrame(framePage *rod.Page) {
	_, _ = framePage.Context(context.Background()).Eval("location.reload()")
}

// navigateKrsMenu re-enters the KRS page by clicking its menu link, so the main
// frame loads the real KRS form after a frame reset.
func navigateKrsMenu(ctx context.Context, page *rod.Page) {
	menuPage := getActivePage(page, "menu")
	krsLink, err := menuPage.Timeout(5 * time.Second).ElementX("//a[contains(., 'Kartu Rencana Studi')]")
	if err == nil && krsLink != nil {
		ui.LogInfo("Mengakses menu Kartu Rencana Studi...")
		krsLink.MustClick()
	}
}

// reenterKrsPage restores the main frame back to the class-selection page.
// After a recovery reload the main frame often lands on the dashboard or the
// KRS list — neither has the course table — so the "Tambah" button must be
// clicked again (same as the initial navigation) to reach the selection table.
func reenterKrsPage(ctx context.Context, page *rod.Page, xpathTambah string) {
	ui.LogInfo("Re-navigasi ke halaman pemilihan kelas...")

	// Tunggu halaman stabil setelah navigasi sebelumnya
	_ = page.Timeout(10 * time.Second).WaitStable(500 * time.Millisecond)

	mainPage := getActivePage(page, "main")

	// Sudah di halaman pemilihan kelas?
	if _, err := mainPage.Timeout(5 * time.Second).Element(".table-common"); err == nil {
		ui.LogSuccess("Sudah kembali di halaman pemilihan kelas.")
		return
	}

	// Berada di daftar KRS (tombol 'Tambah' tampil)? Klik ulang untuk masuk ke
	// halaman pemilihan kelas.
	tambah, err := mainPage.Timeout(5 * time.Second).ElementX(xpathTambah)
	if err == nil && tambah != nil {
		ui.LogInfo("Tombol 'Tambah' diklik ulang untuk membuka Halaman Pemilihan Kelas...")
		time.Sleep(1 * time.Second)
		tambah.MustClick()
		// Tunggu tabel muncul setelah klik Tambah
		_ = page.Timeout(15 * time.Second).WaitStable(500 * time.Millisecond)
		return
	}

	// Frame ter-reset ke dashboard: masuk ulang lewat menu KRS, lalu klik Tambah.
	navigateKrsMenu(ctx, page)
	time.Sleep(3 * time.Second)
	mainPage = getActivePage(page, "main")
	tambah, err = mainPage.Timeout(10 * time.Second).ElementX(xpathTambah)
	if err == nil && tambah != nil {
		ui.LogInfo("Sudah di daftar KRS, mengklik tombol 'Tambah'...")
		time.Sleep(1 * time.Second)
		tambah.MustClick()
		_ = page.Timeout(15 * time.Second).WaitStable(500 * time.Millisecond)
	}
}

// loginLogic automates the logging in process and waits for the dashboard to appear
func loginLogic(ctx context.Context, page *rod.Page, baseURL, nim, password string, timeoutSec int) bool {
	// A. Cek apakah saat ini kita SUDAH berada di dashboard (misal jika browser sudah terbuka dan session aktif)
	hasKrs, _ := page.Timeout(500 * time.Millisecond).ElementX("//a[contains(., 'Kartu Rencana') or contains(., 'Logout') or contains(., 'Keluar')]")
	hasFrame, _ := page.Timeout(500 * time.Millisecond).ElementsX("//frame[@name='menu'] | //iframe[@name='menu']")
	if (hasKrs != nil) || (len(hasFrame) > 0) {
		ui.LogSuccess("Sesi aktif terdeteksi! Langsung menuju Dashboard.")
		return true
	}

	// B. Daftarkan handler dialog untuk mendeteksi alert (misal password salah) agar tidak nge-hang
	go page.EachEvent(func(e *proto.PageJavascriptDialogOpening) {
		ui.LogError("Alert SIAKAD: " + e.Message)
		// Setujui dialog untuk menutup popup alert agar halaman tidak terkunci
		_ = proto.PageHandleJavaScriptDialog{
			Accept:     true,
			PromptText: "",
		}.Call(page)
	})

	// C. Jika belum di dashboard, baru navigasi ke index.php
	url := baseURL + "index.php"
	ui.LogInfo("Menghubungi website: " + url + " ...")
	if err := page.Context(ctx).Navigate(url); err != nil {
		ui.LogError("Gagal memuat halaman login: " + err.Error())
		return false
	}

	// D. Cek apakah ada form login (#username) di halaman yang baru dimuat
	usernameEl, err := page.Timeout(5 * time.Second).Element("#username")
	if err != nil {
		// Jika form login tidak ada, mungkin langsung diarahkan ke dashboard
		links, err2 := page.Timeout(2 * time.Second).ElementsX("//a[contains(., 'Kartu Rencana') or contains(., 'Logout') or contains(., 'Keluar')]")
		if err2 == nil && len(links) > 0 {
			ui.LogSuccess("Sesi aktif terdeteksi (Auto-Redirect)! Menuju Dashboard.")
			return true
		}
		ui.LogError("Halaman login dimuat, tetapi form input 'username' tidak ditemukan!")
		return false
	}

	// E. Jika form login ditemukan, lakukan input credentials
	ui.LogInfo("Halaman login berhasil dimuat. Menyiapkan autentikasi...")
	
	// Input username dengan delay kecil agar form event ke-trigger
	usernameEl.MustInput(nim)
	time.Sleep(500 * time.Millisecond)

	passwordEl, err := page.Timeout(5 * time.Second).Element("#password")
	if err != nil {
		ui.LogError("Input field 'password' tidak ditemukan!")
		return false
	}
	passwordEl.MustInput(password)
	time.Sleep(500 * time.Millisecond)

	// F. Klik Tombol Login
	loginBtn, err := page.Timeout(5 * time.Second).ElementX("//input[@type='button' and @value='Login']")
	if err != nil {
		// Fallback ke input submit standar
		loginBtn, err = page.Timeout(5 * time.Second).Element("input[type='submit']")
	}
	if err == nil && loginBtn != nil {
		ui.LogInfo("Menekan tombol login...")
		loginBtn.MustClick()
	} else {
		ui.LogError("Tombol login tidak ditemukan di halaman!")
		return false
	}

	ui.LogInfo("Mengirim data masuk... Menunggu halaman dashboard...")

	// G. Deteksi Dashboard Berhasil
	start := time.Now()
	for time.Since(start) < time.Duration(timeoutSec)*time.Second {
		info, _ := page.Info()
		if info != nil && strings.Contains(strings.ToLower(info.URL), "utama.php") {
			ui.LogSuccess("Login Berhasil! (Dashboard utama.php)")
			return true
		}

		// A. Cek keberadaan frame menu (Non-blocking dengan 500ms timeout)
		el, err := page.Timeout(500 * time.Millisecond).ElementsX("//frame[@name='menu'] | //iframe[@name='menu']")
		if err == nil && len(el) > 0 {
			ui.LogSuccess("Login Berhasil! (Dashboard Frame)")
			return true
		}

		// B. Cek link KRS langsung (Portal Baru) (Non-blocking dengan 500ms timeout)
		links, err := page.Timeout(500 * time.Millisecond).ElementsX("//a[contains(., 'Kartu Rencana Studi')]")
		if err == nil && len(links) > 0 {
			ui.LogSuccess("Login Berhasil! (Portal Tanpa Frame)")
			return true
		}

		// C. Cek Fallback: Form login (#username) sudah hilang, dan URL bukan halaman login awal
		_, err = page.Timeout(200 * time.Millisecond).Element("#username")
		if err != nil {
			if info != nil && !strings.Contains(strings.ToLower(info.URL), "index.php") && !strings.Contains(strings.ToLower(info.URL), "login") {
				// Cek apakah halaman ini adalah halaman error
				bodyEl, err := page.Element("body")
				if err == nil && bodyEl != nil {
					pageText, err := bodyEl.Text()
					if err == nil {
						lowerText := strings.ToLower(pageText)
						if strings.Contains(lowerText, "login tidak berhasil") || strings.Contains(lowerText, "tidak boleh kosong") {
							ui.LogError("Terdeteksi gagal login karena input tidak terbaca! Melakukan login ulang...")
							return loginLogic(ctx, page, baseURL, nim, password, timeoutSec)
						}
					}
				}
				
				ui.LogSuccess("Login Berhasil! (Form login hilang & Halaman berpindah)")
				return true
			}
		}

		time.Sleep(500 * time.Millisecond)
	}

	ui.LogError("Gagal mendeteksi halaman dashboard (Timeout). Periksa kembali NIM/Password Anda.")
	return false
}

// waitUntilWar halts execution with keep-alive page reloads until target time is reached
func waitUntilWar(ctx context.Context, page *rod.Page, targetTimeStr string, refreshInterval int, baseURL, nim, password string, timeoutSec int) {
	if targetTimeStr == "" {
		return
	}

	ui.LogInfo("STANDBY: Menunggu jadwal KRS aktif pada jam " + targetTimeStr + "...")
	lastRefresh := time.Now()

	for {
		nowStr := time.Now().Format("15:04:05")
		if nowStr >= targetTimeStr {
			ui.LogSuccess("WAKTU WAR TIBA (" + nowStr + ")! MEMULAI EKSEKUSI...")
			break
		}

		// Keep-Alive Refresh agar sesi login tidak expired
		if time.Since(lastRefresh) > time.Duration(refreshInterval)*time.Second {
			ui.LogInfo("Menyegarkan sesi browser (Keep-Alive)...")
			_ = page.Context(ctx).Reload()
			lastRefresh = time.Now()
			time.Sleep(2 * time.Second)

			// Deteksi jika ter-logout otomatis saat refresh
			usernameField, err := page.Element("#username")
			if err == nil && usernameField != nil {
				ui.LogWarning("Sesi Anda terputus! Mencoba login ulang otomatis...")
				loginLogic(ctx, page, baseURL, nim, password, timeoutSec)
			}
		}

		nextRefresh := int(time.Duration(refreshInterval)*time.Second-time.Since(lastRefresh)) / int(time.Second)
		fmt.Printf("\r[🕒] Jam: %s | Target: %s | Refresh Sesi: %ds ", nowStr, targetTimeStr, nextRefresh)
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println()
}

// StartWarEngine runs the main automated KRS ticking loop
func StartWarEngine(ctx context.Context,
	driver domain.BrowserDriver,
	courses []domain.TargetCourse,
	schTime string,
	schRefreshIntervalSec int,
	schRetryDelaySec float64,
	schMaxRetry int,
	nim, password, baseURL string,
	ssSaveDir string,
	ssService domain.ScreenshotService) {

	rodDriver, ok := driver.(*RodDriver)
	if !ok || rodDriver.page == nil {
		ui.LogError("Driver browser tidak valid atau belum diinisialisasi!")
		return
	}

	page := rodDriver.page
	sabarWait := 600 // default wait timeout (10 Menit)

	// 1. Jalankan Logika Login
	if !loginLogic(ctx, page, baseURL, nim, password, sabarWait) {
		return
	}

	// 2. Jalankan Timer Tunggu War KRS Aktif
	waitUntilWar(ctx, page, schTime, schRefreshIntervalSec, baseURL, nim, password, sabarWait)

	// 3. Navigasi Menuju Halaman KRS
	xpathTambah := "//*[(self::a or self::input) and (contains(@value, 'Tambah') or contains(., 'Tambah'))]"

	// Pengecekan awal: Apakah kita sudah berada di halaman Tambah KRS atau halaman pemilihan kelas?
	mainPageCheck := getActivePage(page, "main")
	hasTambah, _ := mainPageCheck.Timeout(1 * time.Second).ElementX(xpathTambah)
	hasTable, _ := mainPageCheck.Timeout(1 * time.Second).Element(".table-common")

	if hasTambah != nil || hasTable != nil {
		ui.LogSuccess("Sudah berada di halaman war KRS! Melewati navigasi menu.")
	} else {
		for {
			// Cek logout otomatis (Non-blocking check)
			usernameField, err := page.Timeout(500 * time.Millisecond).Element("#username")
			if err == nil && usernameField != nil {
				ui.LogWarning("Sesi putus saat navigasi! Mengulang login...")
				loginLogic(ctx, page, baseURL, nim, password, sabarWait)
			}

			menuPage := getActivePage(page, "menu")
			krsLink, err := menuPage.Timeout(10 * time.Second).ElementX("//a[contains(., 'Kartu Rencana Studi')]")
			if err == nil && krsLink != nil {
				ui.LogInfo("Mengakses menu Kartu Rencana Studi...")
				krsLink.MustClick()
				break
			}

			if isNetworkError(page) || isNetworkError(menuPage) {
				ui.LogWarning("Koneksi terputus (Network Error)! Melakukan reload...")
				_ = page.Reload()
				time.Sleep(3 * time.Second)
				continue
			}

			ui.LogInfo("Menu KRS belum ditemukan! Menunggu...")
			time.Sleep(2 * time.Second)
		}
	}

	// 4. Klik Tombol "Tambah" KRS
	tambahAttempt := 1
	for {
		mainPage := getActivePage(page, "main")

		// Pengecekan awal: Jika sudah berada di halaman pemilihan kelas (tabel KRS sudah muncul), langsung bypass!
		_, errTable := mainPage.Timeout(1 * time.Second).Element(".table-common")
		if errTable == nil {
			ui.LogSuccess("Halaman Pemilihan Kelas terdeteksi aktif! Melewati tombol 'Tambah'.")
			break
		}

		tambahBtn, err := mainPage.Timeout(15 * time.Second).ElementX(xpathTambah)
		if err == nil && tambahBtn != nil {
			ui.LogSuccess("Tombol 'Tambah' ditemukan! Menunggu halaman stabil...")
			// Tunggu halaman sepenuhnya selesai loading sebelum klik
			_ = mainPage.Timeout(10 * time.Second).WaitStable(1 * time.Second)
			time.Sleep(1 * time.Second)
			ui.LogInfo("Mengklik tombol 'Tambah'...")
			tambahBtn.MustClick()
			// Tunggu halaman pemilihan kelas termuat setelah klik
			_ = page.Timeout(15 * time.Second).WaitStable(1 * time.Second)
			break
		}

		if isNetworkError(page) || isNetworkError(mainPage) {
			ui.LogWarning("Koneksi terputus (Network Error)! Melakukan reload frame utama...")
			reloadFrame(mainPage)
			time.Sleep(3 * time.Second)
			continue
		}

		ui.LogInfo(fmt.Sprintf("[%s] Tombol 'Tambah' belum aktif (Percobaan %d). Menunggu...", time.Now().Format("15:04:05"), tambahAttempt))
		time.Sleep(1 * time.Second)

		tambahAttempt++
		time.Sleep(time.Duration(schRetryDelaySec * float64(time.Second)))
	}

	attempt := 1

	// 5. Loop War Utama (Centang & Submit Kelas)
	for schMaxRetry == 0 || attempt <= schMaxRetry {
		ui.LogInfo(fmt.Sprintf("--- PERCOBAAN KRS WAR KE-%d ---", attempt))
		mainPage := getActivePage(page, "main")

		if isNetworkError(page) || isNetworkError(mainPage) {
			ui.LogWarning("Koneksi terputus saat mencoba load KRS (Network Error)! Reload frame...")
			reloadFrame(mainPage)
			time.Sleep(3 * time.Second)
			attempt++
			continue
		}

		// Tunggu hingga tabel mata kuliah termuat
		_, err := mainPage.Timeout(15 * time.Second).Element(".table-common")
		if err != nil {
			ui.LogWarning("Tabel mata kuliah belum muncul. Re-navigasi...")
			reenterKrsPage(ctx, page, xpathTambah)
			attempt++
			continue
		}

		// Tunggu DOM stabil setelah tabel muncul
		_ = mainPage.Timeout(5 * time.Second).WaitStable(500 * time.Millisecond)

		// Otomatis klik ekspansi semester jika menggunakan accordion
		expands, err := mainPage.Timeout(5 * time.Second).ElementsX("//a[contains(text(), 'Paket Semester')]")
		if err == nil {
			for _, exp := range expands {
				_, _ = exp.Eval("this.click()")
			}
		}
		time.Sleep(2 * time.Second)

		// Memindai baris-baris kelas pada tabel (dengan retry jika DOM masih stale)
		mainPage = getActivePage(page, "main") // Re-acquire fresh reference
		var rows rod.Elements
		for retryRow := 0; retryRow < 3; retryRow++ {
			rows, err = mainPage.Elements("tr")
			if err == nil {
				break
			}
			ui.LogWarning(fmt.Sprintf("DOM belum stabil (percobaan %d/3), menunggu...", retryRow+1))
			time.Sleep(3 * time.Second)
			mainPage = getActivePage(page, "main") // Re-acquire
		}
		if err != nil {
			ui.LogError("Gagal memindai baris tabel setelah 3x retry. Re-navigasi...")
			reenterKrsPage(ctx, page, xpathTambah)
			attempt++
			continue
		}

		tickedCount := 0
		for _, row := range rows {
			cols, err := row.Elements("td")
			if err == nil && len(cols) >= 4 {
				kwText, errKw := cols[2].Text()
				mwText, errMw := cols[3].Text()
				if errKw != nil || errMw != nil {
					continue
				}

				kw := strings.TrimSpace(kwText) // Kolom kelas
				mw := strings.TrimSpace(mwText) // Kolom nama mata kuliah

				for _, target := range courses {
					if strings.Contains(strings.ToLower(mw), strings.ToLower(target.Nama)) && kw == target.Kelas {
						cb, err := cols[1].Element("input[name='kodeMkul[]']")
						if err == nil && cb != nil {
							// Cek apakah sudah tercentang
							checkedVal, err := cb.Property("checked")
							if err == nil {
								if !checkedVal.Bool() {
									_ = cb.Click(proto.InputMouseButtonLeft, 1) // Safe click tanpa panic
									ui.LogSuccess(fmt.Sprintf("DICENTANG: %s (%s)", mw, kw))
									time.Sleep(300 * time.Millisecond) // jeda setelah mencentang agar sinkron
								} else {
									ui.LogSuccess(fmt.Sprintf("SUDAH TERCENTANG: %s (%s)", mw, kw))
								}
								tickedCount++
							}
						}
					}
				}
			}
		}

		// Jika ada mata kuliah target yang tercentang, lakukan submit
		if tickedCount > 0 {
			ui.LogInfo(fmt.Sprintf("Menyerahkan %d mata kuliah target ke SIAKAD...", tickedCount))
			time.Sleep(500 * time.Millisecond) // jeda sebelum klik submit agar halaman stabil
			submitBtn, err := mainPage.ElementX("//input[@name='btnProses' or @name='btnAdd']")
			if err == nil && submitBtn != nil {
				_ = submitBtn.Click(proto.InputMouseButtonLeft, 1)
			} else {
				ui.LogError("Tombol submit (btnProses/btnAdd) tidak ditemukan!")
				attempt++
				continue
			}

			// Tunggu respon server — halaman harus berpindah dari "Daftar Matakuliah
			// Ditawarkan" ke halaman "Hasil Tambah KRS" sebelum kita bisa menilai
			// apakah pengambilan berhasil atau gagal.
			ui.LogInfo(fmt.Sprintf("Menunggu konfirmasi server... Sabar %ds", sabarWait))

			// Tahap 1: Tunggu sampai halaman BERUBAH (bukan lagi halaman pemilihan kelas)
			pageChanged := false
			startWait := time.Now()
			for time.Since(startWait) < time.Duration(sabarWait)*time.Second {
				if isNetworkError(page) {
					ui.LogWarning("Koneksi terputus saat submit (Network Error)!")
					reloadFrame(mainPage)
					time.Sleep(3 * time.Second)
					break
				}

				// Cek apakah halaman sudah berpindah (sudah bukan halaman pemilihan kelas)
				freshMain := getActivePage(page, "main")
				bodyEl, err := freshMain.Timeout(1 * time.Second).Element("body")
				if err != nil {
					time.Sleep(1 * time.Second)
					continue
				}
				pageText, err := bodyEl.Text()
				if err != nil {
					time.Sleep(1 * time.Second)
					continue
				}
				lowerText := strings.ToLower(pageText)

				// Halaman sudah berpindah ke "Hasil Tambah KRS" → kita bisa analisis
				if strings.Contains(lowerText, "hasil tambah krs") {
					pageChanged = true
					ui.LogInfo("Halaman 'Hasil Tambah KRS' terdeteksi, menganalisis hasil...")

					// Cek apakah ada matkul yang GAGAL
					if strings.Contains(lowerText, "tidak berhasil") || strings.Contains(lowerText, "penuh") || strings.Contains(lowerText, "prasyarat") || strings.Contains(lowerText, "bentrok") {
						ui.LogWarning("Terdeteksi matkul gagal diambil di halaman Hasil Tambah KRS.")

						// Screenshot halaman hasil gagal untuk referensi
						ssData, ssErr := driver.TakeScreenshot(ctx)
						if ssErr == nil && ssService != nil {
							filename := fmt.Sprintf("failed/war_failed_attempt_%d.png", attempt)
							ssService.QueueScreenshot(ctx, filename, ssData)
						}

						// Navigasi ulang ke halaman pemilihan kelas (BUKAN history.back)
						// history.back() tidak bisa dipakai karena halaman kelas di-load via POST form
						ui.LogWarning("Matkul gagal! Navigasi ulang ke halaman pemilihan kelas...")
						navigateKrsMenu(ctx, page)
						time.Sleep(3 * time.Second)
						// Klik tombol Tambah lagi
						retryMain := getActivePage(page, "main")
						retryTambah, errT := retryMain.Timeout(10 * time.Second).ElementX(xpathTambah)
						if errT == nil && retryTambah != nil {
							ui.LogInfo("Mengklik ulang tombol 'Tambah'...")
							_ = retryMain.Timeout(10 * time.Second).WaitStable(1 * time.Second)
							retryTambah.MustClick()
							_ = page.Timeout(15 * time.Second).WaitStable(1 * time.Second)
						}
					} else {
						// Semua berhasil!
						ssData, ssErr := driver.TakeScreenshot(ctx)
						if ssErr == nil && ssService != nil {
							filename := fmt.Sprintf("success/war_success_attempt_%d.png", attempt)
							ssService.QueueScreenshot(ctx, filename, ssData)
						}
						ui.LogSuccess("SEMUA mata kuliah berhasil disubmit! Silakan periksa dashboard SIAKAD Anda.")
						goto warDone
					}
					break
				}

				// Halaman sudah berpindah ke Kartu Rencana Studi (sukses tanpa halaman hasil)
				if strings.Contains(lowerText, "kartu rencana studi") && !strings.Contains(lowerText, "daftar matakuliah ditawarkan") {
					pageChanged = true
					ssData, ssErr := driver.TakeScreenshot(ctx)
					if ssErr == nil && ssService != nil {
						filename := fmt.Sprintf("success/war_success_attempt_%d.png", attempt)
						ssService.QueueScreenshot(ctx, filename, ssData)
					}
					ui.LogSuccess("Mata kuliah berhasil disubmit! Silakan periksa dashboard SIAKAD Anda.")
					goto warDone
				}

				time.Sleep(1 * time.Second)
			}

			if !pageChanged {
				ui.LogWarning("Timeout menunggu halaman hasil. Server tidak merespon, merefresh...")
				reenterKrsPage(ctx, page, xpathTambah)
				time.Sleep(2 * time.Second)
			}
			attempt++
			continue
		} else {
			ui.LogWarning("Mata kuliah target tidak ditemukan pada halaman ini. Menunggu...")
			time.Sleep(time.Duration(schRetryDelaySec * float64(time.Second)))
			attempt++
		}
	}

warDone:
	ui.LogSuccess("Proses war selesai. Browser dibiarkan standby untuk verifikasi manual.")
	ui.LogInfo("Membuka folder hasil tangkapan layar (" + ssSaveDir + ")...")
	openFolder(ssSaveDir)
	ui.Prompt("Tekan Enter jika sudah selesai untuk menutup browser", "")
}

// openFolder opens the given directory path in the OS default file explorer
func openFolder(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default: // linux
		cmd = exec.Command("xdg-open", path)
	}
	_ = cmd.Start()
}

// isNetworkError checks if the page has crashed to a Chrome connection error page
func isNetworkError(page *rod.Page) bool {
	if page == nil {
		return false
	}
	info, err := page.Info()
	if err == nil && info != nil && strings.HasPrefix(info.URL, "chrome-error://") {
		return true
	}

	bodyEl, err := page.Element("body")
	if err == nil && bodyEl != nil {
		text, err := bodyEl.Text()
		if err == nil {
			lower := strings.ToLower(text)
			if strings.Contains(lower, "err_connection_") ||
				strings.Contains(lower, "err_name_not_resolved") ||
				strings.Contains(lower, "err_internet_disconnected") ||
				strings.Contains(lower, "this site can’t be reached") ||
				strings.Contains(lower, "situs ini tidak dapat dijangkau") {
				return true
			}
		}
	}
	return false
}
