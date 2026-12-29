package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"godepo/internal/config"
	"godepo/internal/inventory"
	"godepo/internal/model"
	"godepo/internal/processor"
	"godepo/internal/storage"
)

var menuOptions = [5]string{
	"Ürünleri Listele",
	"Kategori Özeti",
	"Düşük Stoklu Ürünler",
	"Siparişleri İşle",
	"Çıkış",
}

type App struct {
	cfg      config.Config
	store    inventory.Store
	engine   *processor.Engine
	in       io.Reader
	out      io.Writer
	writeErr error
}

func NewApp(cfg config.Config, store inventory.Store, engine *processor.Engine, in io.Reader, out io.Writer) *App {
	return &App{
		cfg:    cfg,
		store:  store,
		engine: engine,
		in:     in,
		out:    out,
	}
}

type inputEvent struct {
	text string
	err  error
}

func (a *App) Run(sigCtx context.Context) error {
	inputCh := make(chan inputEvent)
	done := make(chan struct{})
	defer close(done)

	go func() {
		defer close(inputCh)
		scanner := bufio.NewScanner(a.in)
		for scanner.Scan() {
			select {
			case inputCh <- inputEvent{text: scanner.Text()}:
			case <-done:
				return
			case <-sigCtx.Done():
				return
			}
		}
		if err := scanner.Err(); err != nil {
			select {
			case inputCh <- inputEvent{err: err}:
			case <-done:
			case <-sigCtx.Done():
			}
		}
	}()

	for {
		if sigCtx.Err() != nil {
			a.printf("\nKapatma sinyali alındı. Güvenli şekilde çıkılıyor...\n")
			if a.writeErr != nil {
				return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
			}
			return nil
		}

		a.printMenu()
		if a.writeErr != nil {
			return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
		}

		var ev inputEvent
		var ok bool
		select {
		case <-sigCtx.Done():
			a.printf("\nKapatma sinyali alındı. Güvenli şekilde çıkılıyor...\n")
			if a.writeErr != nil {
				return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
			}
			return nil
		case ev, ok = <-inputCh:
		}

		if !ok {
			a.printf("\nGirdi sonlandı. Çıkılıyor...\n")
			if a.writeErr != nil {
				return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
			}
			return nil
		}
		if ev.err != nil {
			return fmt.Errorf("girdi okunamadı: %w", ev.err)
		}

		choice := strings.TrimSpace(ev.text)
		switch choice {
		case "1":
			a.listProducts()
		case "2":
			a.showCategorySummary()
		case "3":
			a.showLowStock()
		case "4":
			a.processOrders(sigCtx)
			if sigCtx.Err() != nil {
				a.printf("\nKapatma sinyali alındı. İşlemdeki siparişler tamamlandı ve rapor kaydedildi.\n")
				if a.writeErr != nil {
					return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
				}
				return nil
			}
		case "5":
			a.printf("Godepo kapatılıyor. İyi günler!\n")
			if a.writeErr != nil {
				return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
			}
			return nil
		default:
			a.printf("Hata: Geçersiz seçim %q. Lütfen 1-%d arasında bir sayı girin.\n", choice, len(menuOptions))
		}
		if a.writeErr != nil {
			return fmt.Errorf("çıktı yazılamadı: %w", a.writeErr)
		}
	}
}

func (a *App) printMenu() {
	a.printf("\n=== GODEPO - Stok ve Sipariş İşleme Sistemi ===\n")
	for i, label := range menuOptions {
		a.printf("%d. %s\n", i+1, label)
	}
	a.printf("Seçiminiz: ")
}

func (a *App) listProducts() {
	products := a.store.ListSorted()
	if len(products) == 0 {
		a.printf("Stokta kayıtlı ürün bulunmuyor.\n")
		return
	}

	a.printf("\n--- Ürün Listesi (Kategori -> Ad) ---\n")
	tw := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	ew := &errWriter{w: tw}
	ew.printf("ID\tKATEGORİ\tAD\tFİYAT (TL)\tSTOK\n")
	ew.printf("--\t--------\t--\t----------\t----\n")
	for _, p := range products {
		ew.printf("%s\t%s\t%s\t%.2f\t%d\n", p.ID, p.Category, p.Name, p.Price, p.Stock)
	}
	if ew.err != nil {
		a.printf("Uyarı: Tablo çıktısı yazılamadı: %v\n", ew.err)
		return
	}
	if err := tw.Flush(); err != nil {
		a.printf("Uyarı: Tablo çıktısı yazılamadı: %v\n", err)
	}
}

func (a *App) showCategorySummary() {
	summaries := a.store.CategoryTotals()
	if len(summaries) == 0 {
		a.printf("Kategori özeti için ürün bulunmuyor.\n")
		return
	}

	a.printf("\n--- Kategori Bazında Stok Değeri ---\n")
	tw := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	ew := &errWriter{w: tw}
	ew.printf("KATEGORİ\tÜRÜN ÇEŞİDİ\tTOPLAM ADET\tTOPLAM DEĞER (TL)\n")
	ew.printf("--------\t-----------\t-----------\t-----------------\n")
	var grandTotal float64
	for _, s := range summaries {
		ew.printf("%s\t%d\t%d\t%.2f\n", s.Category, s.ProductCount, s.TotalUnits, s.TotalValue)
		grandTotal += s.TotalValue
	}
	ew.printf("\nTOPLAM\t\t\t%.2f\n", grandTotal)
	if ew.err != nil {
		a.printf("Uyarı: Tablo çıktısı yazılamadı: %v\n", ew.err)
		return
	}
	if err := tw.Flush(); err != nil {
		a.printf("Uyarı: Tablo çıktısı yazılamadı: %v\n", err)
	}
}

func (a *App) showLowStock() {
	low := a.store.LowStock(a.cfg.LowStockThreshold)
	a.printf("\n--- Düşük Stoklu Ürünler (Eşik < %d) ---\n", a.cfg.LowStockThreshold)
	if len(low) == 0 {
		a.printf("Eşiğin altında ürün bulunmuyor.\n")
		return
	}

	tw := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	ew := &errWriter{w: tw}
	ew.printf("ID\tKATEGORİ\tAD\tSTOK\tFİYAT (TL)\n")
	ew.printf("--\t--------\t--\t----\t----------\n")
	for _, p := range low {
		ew.printf("%s\t%s\t%s\t%d\t%.2f\n", p.ID, p.Category, p.Name, p.Stock, p.Price)
	}
	if ew.err != nil {
		a.printf("Uyarı: Tablo çıktısı yazılamadı: %v\n", ew.err)
		return
	}
	if err := tw.Flush(); err != nil {
		a.printf("Uyarı: Tablo çıktısı yazılamadı: %v\n", err)
	}
}

func (a *App) processOrders(sigCtx context.Context) {
	orders, err := storage.LoadOrders(a.cfg.OrdersFile)
	if err != nil {
		a.printf("Hata: %v\n", err)
		return
	}
	if len(orders) == 0 {
		a.printf("İşlenecek sipariş bulunamadı (%s).\n", a.cfg.OrdersFile)
		return
	}

	a.printf("\n%d sipariş, %d worker (kuyruk: %d, zaman aşımı: %s) ile işleniyor...\n",
		len(orders), a.cfg.Workers, a.cfg.QueueSize, a.cfg.Timeout)

	report, logErr := a.engine.ProcessOrders(sigCtx, orders)
	if logErr != nil {
		a.printf("Uyarı: Log yazımında hata oluştu: %v\n", logErr)
	}

	a.printReport(report)

	productsPath, err := storage.SaveJSON(a.cfg.OutputDir, "updated_products.json", a.store.Snapshot())
	if err != nil {
		a.printf("Hata: Güncel stok kaydedilemedi: %v\n", err)
	} else {
		a.printf("Güncel stok kaydedildi: %s\n", productsPath)
	}

	reportPath, err := storage.SaveJSON(a.cfg.OutputDir, "summary_report.json", report)
	if err != nil {
		a.printf("Hata: Özet rapor kaydedilemedi: %v\n", err)
	} else {
		a.printf("Özet rapor kaydedildi: %s\n", reportPath)
	}
	a.printf("İşlem logu: %s\n", a.cfg.LogFile)
}

func (a *App) printReport(r model.SummaryReport) {
	a.printf("\n--- İşleme Özeti ---\n")
	a.printf("Toplam işlenen : %d\n", r.TotalOrders)
	a.printf("Tamamlanan     : %d\n", r.CompletedOrders)
	a.printf("Başarısız      : %d\n", r.FailedOrders)
	a.printf("Zaman aşımı    : %d\n", r.TimedOutOrders)
	if r.Interrupted {
		a.printf("Durum          : Ctrl+C nedeniyle yeni sipariş alımı durduruldu\n")
	}
	a.printf("Toplam ciro    : %.2f TL (Komisyon dahil, komisyon: %.2f TL)\n", r.TotalRevenue, r.TotalFees)

	if len(r.CategoryRevenue) > 0 {
		a.printf("\nKategori Bazında Ciro:\n")
		cats := make([]string, 0, len(r.CategoryRevenue))
		for c := range r.CategoryRevenue {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		for _, c := range cats {
			a.printf("  - %-15s : %.2f TL\n", c, r.CategoryRevenue[c])
		}
	}

	if len(r.FailureReasons) > 0 {
		a.printf("\nHata Nedenleri:\n")
		reasons := make([]string, 0, len(r.FailureReasons))
		for reason := range r.FailureReasons {
			reasons = append(reasons, reason)
		}
		sort.Strings(reasons)
		for _, reason := range reasons {
			a.printf("  - %-40s : %d\n", reason, r.FailureReasons[reason])
		}
	}
}

type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) printf(format string, args ...any) {
	if e.err != nil {
		return
	}
	if _, err := fmt.Fprintf(e.w, format, args...); err != nil {
		e.err = err
	}
}

func (a *App) printf(format string, args ...any) {
	if a.writeErr != nil {
		return
	}
	if _, err := fmt.Fprintf(a.out, format, args...); err != nil {
		a.writeErr = err
	}
}
