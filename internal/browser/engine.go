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

	// Input username & password dengan event dispatch agar terdaftar di JavaScript form
	usernameEl.MustSelectAllText().MustInput(nim)
	_, _ = usernameEl.Eval("this.dispatchEvent(new Event('input', { bubbles: true })); this.dispatchEvent(new Event('change', { bubbles: true }));")
	time.Sleep(300 * time.Millisecond)

	passwordEl, err := page.Timeout(5 * time.Second).Element("#password")
	if err != nil {
		ui.LogError("Input field 'password' tidak ditemukan!")
		return false
	}
	passwordEl.MustSelectAllText().MustInput(password)
	_, _ = passwordEl.Eval("this.dispatchEvent(new Event('input', { bubbles: true })); this.dispatchEvent(new Event('change', { bubbles: true }));")
	time.Sleep(300 * time.Millisecond)

	// F. Klik Tombol Login
	loginBtn, err := page.Timeout(5 * time.Second).ElementX("//input[@type='button' and @value='Login']")
	if err != nil {
		loginBtn, err = page.Timeout(5 * time.Second).Element("input[type='submit']")
	}
	if err == nil && loginBtn != nil {
		ui.LogInfo("Menekan tombol login...")
		loginBtn.MustClick()
	} else {
		ui.LogError("Tombol login tidak ditemukan di halaman!")
		return false
	}

	ui.LogInfo("Mengirim data masuk... Menunggu konfirmasi login...")

	// G. Deteksi Dashboard Berhasil vs Gagal Login
	start := time.Now()
	for time.Since(start) < time.Duration(timeoutSec)*time.Second {
		// 1. Deteksi Halaman Gagal Login (misal: "User Name dan Password tidak boleh kosong")
		failInfo, errFail := page.Timeout(200 * time.Millisecond).Element("#login-box-info, img[alt='Login tidak berhasil']")
		if errFail == nil && failInfo != nil {
			ui.LogWarning("Login tidak berhasil (Input belum terkirim sempurna). Mengulang login otomatis...")
			time.Sleep(1 * time.Second)
			kembaliLink, errK := page.ElementX("//a[contains(., 'kembali')]")
			if errK == nil && kembaliLink != nil {
				_ = kembaliLink.Click(proto.InputMouseButtonLeft, 1)
			} else {
				_ = page.Navigate(baseURL + "index.php")
			}
			time.Sleep(1500 * time.Millisecond)
			return loginLogic(ctx, page, baseURL, nim, password, timeoutSec)
		}

		bodyEl, errB := page.Timeout(200 * time.Millisecond).Element("body")
		if errB == nil && bodyEl != nil {
			pageText, errT := bodyEl.Text()
			if errT == nil {
				lowerText := strings.ToLower(pageText)
				if strings.Contains(lowerText, "login tidak berhasil") || strings.Contains(lowerText, "tidak boleh kosong") {
					ui.LogWarning("Login tidak berhasil terdeteksi dari teks halaman. Mengulang login...")
					time.Sleep(1 * time.Second)
					_ = page.Navigate(baseURL + "index.php")
					time.Sleep(1500 * time.Millisecond)
					return loginLogic(ctx, page, baseURL, nim, password, timeoutSec)
				}
			}
		}

		info, _ := page.Info()
		if info != nil && strings.Contains(strings.ToLower(info.URL), "utama.php") {
			ui.LogSuccess("Login Berhasil! (Dashboard utama.php)")
			return true
		}

		// 2. Cek keberadaan frame menu
		el, err := page.Timeout(300 * time.Millisecond).ElementsX("//frame[@name='menu'] | //iframe[@name='menu']")
		if err == nil && len(el) > 0 {
			ui.LogSuccess("Login Berhasil! (Dashboard Frame)")
			return true
		}

		// 3. Cek link KRS langsung (Portal Baru)
		links, err := page.Timeout(300 * time.Millisecond).ElementsX("//a[contains(., 'Kartu Rencana Studi')]")
		if err == nil && len(links) > 0 {
			ui.LogSuccess("Login Berhasil! (Portal Tanpa Frame)")
			return true
		}

		time.Sleep(500 * time.Millisecond)
	}

	ui.LogError("Gagal mendeteksi halaman dashboard (Timeout). Periksa kembali NIM/Password Anda.")
	return false
}

// waitUntilWar halts execution with keep-alive page reloads until target time is reached
func waitUntilWar(ctx context.Context, page *rod.Page, targetDateStr, targetTimeStr string, refreshInterval int, baseURL, nim, password string, timeoutSec int) {
	timeStr := strings.TrimSpace(targetTimeStr)
	if timeStr == "" {
		return
	}

	dateStr := strings.TrimSpace(targetDateStr)
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	// Normalisasi format waktu (HH:MM -> HH:MM:00 atau H:M:S)
	timeParts := strings.Split(timeStr, ":")
	if len(timeParts) >= 2 {
		hh := timeParts[0]
		mm := timeParts[1]
		ss := "00"
		if len(timeParts) >= 3 {
			ss = timeParts[2]
		}
		if len(hh) == 1 {
			hh = "0" + hh
		}
		if len(mm) == 1 {
			mm = "0" + mm
		}
		if len(ss) == 1 {
			ss = "0" + ss
		}
		timeStr = fmt.Sprintf("%s:%s:%s", hh, mm, ss)
	}

	targetTime, err := time.ParseInLocation("2006-01-02 15:04:05", dateStr+" "+timeStr, time.Local)
	if err != nil {
		ui.LogWarning("Format waktu target tidak valid (" + targetDateStr + " " + targetTimeStr + "), melewati masa tunggu.")
		return
	}

	now := time.Now()
	if !now.Before(targetTime) {
		ui.LogInfo("Waktu target (" + targetTime.Format("2006-01-02 15:04:05") + ") sudah tiba/terlewat. Memulai eksekusi...")
		return
	}

	ui.LogInfo("STANDBY: Menunggu jadwal KRS aktif pada " + targetTime.Format("2006-01-02 15:04:05") + "...")
	lastRefresh := time.Now()

	for {
		now = time.Now()
		if !now.Before(targetTime) {
			ui.LogSuccess("WAKTU WAR TIBA (" + now.Format("2006-01-02 15:04:05") + ")! MEMULAI EKSEKUSI...")
			break
		}

		// Keep-Alive Refresh agar sesi login tidak expired (dilewati jika waktu war tersisa <= 60 detik)
		if time.Since(lastRefresh) > time.Duration(refreshInterval)*time.Second && targetTime.Sub(now) > 60*time.Second {
			fmt.Println()
			ui.LogInfo("Menyegarkan sesi browser (Keep-Alive)...")
			lastRefresh = time.Now()

			// Gunakan JavaScript location.reload agar tidak terjadi CDP blocking pada frameset SIAKAD
			_, _ = page.Timeout(3 * time.Second).Eval("location.reload()")
			time.Sleep(2 * time.Second)

			// Cek apakah terlempar ke halaman login secara instan via JS
			res, errEval := page.Timeout(3 * time.Second).Eval("() => !!document.querySelector('#username, input[name=\"username\"], input[name=\"user\"]')")
			isLoggedOut := errEval == nil && res != nil && res.Value.Bool()

			if isLoggedOut {
				ui.LogWarning("Sesi Anda terputus! Mencoba login ulang otomatis...")
				loginLogic(ctx, page, baseURL, nim, password, timeoutSec)
			} else {
				ui.LogSuccess("Sesi browser berhasil disegarkan & tetap aktif!")
			}
		}

		nextRefresh := int(time.Duration(refreshInterval)*time.Second-time.Since(lastRefresh)) / int(time.Second)
		if nextRefresh < 0 {
			nextRefresh = 0
		}
		remaining := targetTime.Sub(now)
		remHours := int(remaining.Hours())
		remMinutes := int(remaining.Minutes()) % 60
		remSeconds := int(remaining.Seconds()) % 60

		fmt.Printf("\r[Menunggu] Sekarang: %s | Target: %s | Sisa: %02dj %02dm %02dd | Refresh Sesi: %ds ",
			now.Format("15:04:05"),
			targetTime.Format("2006-01-02 15:04:05"),
			remHours, remMinutes, remSeconds,
			nextRefresh,
		)
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println()
}

// StartWarEngine runs the main automated KRS ticking loop
func StartWarEngine(ctx context.Context,
	driver domain.BrowserDriver,
	courses []domain.TargetCourse,
	schDate string,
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
	sabarWait := 900 // default wait timeout (15 Menit)

	// 1. Jalankan Logika Login
	if !loginLogic(ctx, page, baseURL, nim, password, sabarWait) {
		return
	}

	// 2. Jalankan Timer Tunggu War KRS Aktif
	waitUntilWar(ctx, page, schDate, schTime, schRefreshIntervalSec, baseURL, nim, password, sabarWait)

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

	// Tracking status keberhasilan masing-masing mata kuliah
	pendingCourses := append([]domain.TargetCourse{}, courses...)
	var securedCourses []domain.TargetCourse

	attempt := 1

	// 5. Loop War Utama (Centang & Submit Kelas)
	for schMaxRetry == 0 || attempt <= schMaxRetry {
		if len(pendingCourses) == 0 {
			ui.LogSuccess(fmt.Sprintf("SEMUA (%d) MATA KULIAH TARGET TELAH BERHASIL DIAMBIL!", len(courses)))
			goto warDone
		}

		ui.LogWarHeader(attempt, len(pendingCourses))

		if len(securedCourses) > 0 {
			ui.LogBranch("STATUS", fmt.Sprintf("Mata Kuliah SUDAH AMAN (%d):", len(securedCourses)), false)
			for _, s := range securedCourses {
				ui.LogSubBranch("AMAN", fmt.Sprintf("%s (%s)", s.Nama, s.Kelas), false)
			}
		}

		ui.LogBranch("TARGET", fmt.Sprintf("Mata Kuliah SEDANG DIPERJUANGKAN (%d):", len(pendingCourses)), false)
		for _, p := range pendingCourses {
			ui.LogSubBranch("TARGET", fmt.Sprintf("%s (%s)", p.Nama, p.Kelas), false)
		}

		mainPage := getActivePage(page, "main")

		if isNetworkError(page) || isNetworkError(mainPage) {
			ui.LogBranch("NET-ERR", "Koneksi terputus saat mencoba load KRS! Reload frame...", false)
			reloadFrame(mainPage)
			time.Sleep(3 * time.Second)
			attempt++
			continue
		}

		// Tunggu hingga tabel mata kuliah termuat
		_, err := mainPage.Timeout(15 * time.Second).Element(".table-common")
		if err != nil {
			ui.LogBranch("WARN", "Tabel mata kuliah belum muncul. Re-navigasi...", false)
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
		time.Sleep(1 * time.Second)

		// Memindai baris-baris kelas pada tabel (dengan retry jika DOM masih stale)
		mainPage = getActivePage(page, "main") // Re-acquire fresh reference
		var rows rod.Elements
		for retryRow := 0; retryRow < 3; retryRow++ {
			rows, err = mainPage.Elements("tr")
			if err == nil {
				break
			}
			ui.LogBranch("WARN", fmt.Sprintf("DOM belum stabil (percobaan %d/3), menunggu...", retryRow+1), false)
			time.Sleep(2 * time.Second)
			mainPage = getActivePage(page, "main") // Re-acquire
		}
		if err != nil {
			ui.LogBranch("ERROR", "Gagal memindai baris tabel setelah 3x retry. Re-navigasi...", false)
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

				for _, target := range pendingCourses {
					if strings.Contains(strings.ToLower(mw), strings.ToLower(target.Nama)) && kw == target.Kelas {
						cb, err := cols[1].Element("input[name='kodeMkul[]']")
						if err == nil && cb != nil {
							// Cek apakah sudah tercentang
							checkedVal, err := cb.Property("checked")
							if err == nil {
								if !checkedVal.Bool() {
									_ = cb.Click(proto.InputMouseButtonLeft, 1) // Safe click tanpa panic
									ui.LogBranch("CENTANG", fmt.Sprintf("Berhasil dicentang: %s (%s)", mw, kw), false)
									time.Sleep(200 * time.Millisecond) // jeda setelah mencentang agar sinkron
								} else {
									ui.LogBranch("CENTANG", fmt.Sprintf("Sudah tercentang: %s (%s)", mw, kw), false)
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
			ui.LogBranch("SUBMIT", fmt.Sprintf("Mengirim %d mata kuliah target ke server SIAKAD...", tickedCount), false)
			time.Sleep(400 * time.Millisecond) // jeda sebelum klik submit agar halaman stabil
			submitBtn, err := mainPage.ElementX("//input[@name='btnProses' or @name='btnAdd']")
			if err == nil && submitBtn != nil {
				_ = submitBtn.Click(proto.InputMouseButtonLeft, 1)
			} else {
				ui.LogBranch("ERROR", "Tombol submit (btnProses/btnAdd) tidak ditemukan!", false)
				attempt++
				continue
			}

			ui.LogBranch("WAIT", fmt.Sprintf("Menunggu respon konfirmasi server (Maksimal %ds)...", sabarWait), false)

			// Tahap 1: Tunggu sampai halaman BERUBAH (bukan lagi halaman pemilihan kelas)
			pageChanged := false
			startWait := time.Now()
			for time.Since(startWait) < time.Duration(sabarWait)*time.Second {
				if isNetworkError(page) {
					ui.LogBranch("NET-ERR", "Koneksi terputus saat submit! Merefresh frame...", false)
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
					ui.LogBranch("ANALISIS", "Halaman 'Hasil Tambah KRS' diterima! Membedah status matkul...", false)

					// Cek apakah ada matkul yang GAGAL
					if strings.Contains(lowerText, "tidak berhasil") || strings.Contains(lowerText, "penuh") || strings.Contains(lowerText, "prasyarat") || strings.Contains(lowerText, "bentrok") {
						// Screenshot halaman hasil gagal untuk referensi
						ssData, ssErr := driver.TakeScreenshot(ctx)
						if ssErr == nil && ssService != nil {
							filename := fmt.Sprintf("failed/war_failed_attempt_%d.png", attempt)
							ssService.QueueScreenshot(ctx, filename, ssData)
						}

						for _, p := range pendingCourses {
							ui.LogSubBranch("GAGAL", fmt.Sprintf("%s (%s) -> Ditolak server (Kelas penuh / Prasyarat / Bentrok)", p.Nama, p.Kelas), false)
						}

						ui.LogBranch("RETRY", fmt.Sprintf("%d matkul belum berhasil. Menyiapkan retry kilat...", len(pendingCourses)), true)
						navigateKrsMenu(ctx, page)

						// Langsung monitor frame utama sampai tombol Tambah muncul (tanpa sleep statis)
						retryMain := getActivePage(page, "main")
						retryTambah, errT := retryMain.Timeout(10 * time.Second).ElementX(xpathTambah)
						if errT == nil && retryTambah != nil {
							time.Sleep(500 * time.Millisecond)
							retryTambah.MustClick()
							_ = page.Timeout(10 * time.Second).WaitStable(500 * time.Millisecond)
						}
					} else {
						// Semua berhasil!
						for _, p := range pendingCourses {
							ui.LogSubBranch("SUKSES", fmt.Sprintf("%s (%s) -> Berhasil masuk KRS!", p.Nama, p.Kelas), false)
							securedCourses = append(securedCourses, p)
						}
						pendingCourses = []domain.TargetCourse{}

						ssData, ssErr := driver.TakeScreenshot(ctx)
						if ssErr == nil && ssService != nil {
							filename := fmt.Sprintf("success/war_success_attempt_%d.png", attempt)
							ssService.QueueScreenshot(ctx, filename, ssData)
						}
						ui.LogBranch("SUKSES", "SEMUA mata kuliah target berhasil diambil!", true)
						ui.LogSuccess("WAR SELESAI: Seluruh mata kuliah target sukses terdaftar di SIAKAD.")
						goto warDone
					}
					break
				}

				// Halaman sudah berpindah ke Kartu Rencana Studi (sukses tanpa halaman hasil)
				if strings.Contains(lowerText, "kartu rencana studi") && !strings.Contains(lowerText, "daftar matakuliah ditawarkan") {
					pageChanged = true
					for _, p := range pendingCourses {
						ui.LogSubBranch("SUKSES", fmt.Sprintf("%s (%s) -> Berhasil masuk KRS!", p.Nama, p.Kelas), false)
						securedCourses = append(securedCourses, p)
					}
					pendingCourses = []domain.TargetCourse{}

					ssData, ssErr := driver.TakeScreenshot(ctx)
					if ssErr == nil && ssService != nil {
						filename := fmt.Sprintf("success/war_success_attempt_%d.png", attempt)
						ssService.QueueScreenshot(ctx, filename, ssData)
					}
					ui.LogBranch("SUKSES", "SEMUA mata kuliah target berhasil diambil!", true)
					ui.LogSuccess("WAR SELESAI: Seluruh mata kuliah target sukses terdaftar di SIAKAD.")
					goto warDone
				}

				time.Sleep(1 * time.Second)
			}

			if !pageChanged {
				ui.LogBranch("WARN", "Timeout menunggu halaman hasil. Server tidak merespon, merefresh...", true)
				reenterKrsPage(ctx, page, xpathTambah)
				time.Sleep(2 * time.Second)
			}
			attempt++
			continue
		} else {
			ui.LogBranch("WARN", "Mata kuliah target tidak ditemukan pada halaman ini. Menunggu...", true)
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
