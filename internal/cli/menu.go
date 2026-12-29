// Package cli provides the interactive numbered text menu for godepo (FR-19, FR-20).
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

// menuOptions uses a fixed-size array to define the numbered CLI menu (FR-19).
var menuOptions = [5]string{
	"Ürünleri Listele",
	"Kategori Özeti",
	"Düşük Stoklu Ürünler",
	"Siparişleri İşle",
	"Çıkış",
}

// App ties the interactive CLI menu to the store and order processing engine.
type App struct {
	cfg    config.Config
	store  inventory.Store
	engine *processor.Engine
	in     io.Reader
	out    io.Writer
}

// NewApp creates a new CLI App instance.
func NewApp(cfg config.Config, store inventory.Store, engine *processor.Engine, in io.Reader, out io.Writer) *App {
	return &App{
		cfg:    cfg,
		store:  store,
		engine: engine,
		in:     in,
		out:    out,
	}
}

// Run starts the menu loop until the user exits or sigCtx is cancelled.
func (a *App) Run(sigCtx context.Context) error {
	scanner := bufio.NewScanner(a.in)

	for {
		if sigCtx.Err() != nil {
			a.printf("\nKapatma sinyali alındı. Güvenli şekilde çıkılıyor...\n")
			return nil
		}

		a.printMenu()
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("girdi okunamadı: %w", err)
			}
			a.printf("\nGirdi sonlandı. Çıkılıyor...\n")
			return nil
		}

		choice := strings.TrimSpace(scanner.Text())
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
				return nil
			}
		case "5":
			a.printf("Godepo kapatılıyor. İyi günler!\n")
			return nil
		default:
			a.printf("Hata: Geçersiz seçim %q. Lütfen 1-%d arasında bir sayı girin.\n", choice, len(menuOptions))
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
	a.fprintf(tw, "ID\tKATEGORİ\tAD\tFİYAT (TL)\tSTOK\n")
	a.fprintf(tw, "--\t--------\t--\t----------\t----\n")
	for _, p := range products {
		a.fprintf(tw, "%s\t%s\t%s\t%.2f\t%d\n", p.ID, p.Category, p.Name, p.Price, p.Stock)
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
	a.fprintf(tw, "KATEGORİ\tÜRÜN ÇEŞİDİ\tTOPLAM ADET\tTOPLAM DEĞER (TL)\n")
	a.fprintf(tw, "--------\t-----------\t-----------\t-----------------\n")
	var grandTotal float64
	for _, s := range summaries {
		a.fprintf(tw, "%s\t%d\t%d\t%.2f\n", s.Category, s.ProductCount, s.TotalUnits, s.TotalValue)
		grandTotal += s.TotalValue
	}
	a.fprintf(tw, "\nTOPLAM\t\t\t%.2f\n", grandTotal)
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
	a.fprintf(tw, "ID\tKATEGORİ\tAD\tSTOK\tFİYAT (TL)\n")
	a.fprintf(tw, "--\t--------\t--\t----\t----------\n")
	for _, p := range low {
		a.fprintf(tw, "%s\t%s\t%s\t%d\t%.2f\n", p.ID, p.Category, p.Name, p.Stock, p.Price)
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

func (a *App) printf(format string, args ...any) {
	// Stdout write errors are unrecoverable in an interactive terminal session.
	_, _ = fmt.Fprintf(a.out, format, args...)
}

func (a *App) fprintf(w io.Writer, format string, args ...any) {
	// tabwriter reports buffered write errors via Flush(), which the caller handles.
	_, _ = fmt.Fprintf(w, format, args...)
}
