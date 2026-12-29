# godepo – Eşzamanlı Sipariş İşleme Sistemi

`godepo`, yalnızca **Go standart kütüphanesi** kullanılarak geliştirilmiş, komut satırından (CLI) çalışan bir stok ve eşzamanlı sipariş işleme sistemidir.

## Dizin Yapısı

```text
godepo/
├── go.mod
├── README.md
├── cmd/
│   └── godepo/
│       └── main.go               # Giriş noktası, bağımlılık enjeksiyonu ve sinyal yönetimi
├── internal/
│   ├── config/
│   │   └── config.go             # Ortam değişkeni yapılandırması (FR-16)
│   ├── model/
│   │   ├── errors.go             # Sentinel hatalar
│   │   ├── order.go              # Sipariş, kalem, sonuç ve sabit boyutlu durum dizisi
│   │   ├── product.go            # Ürün ve kategori özeti modelleri
│   │   └── report.go             # Özet rapor modeli
│   ├── inventory/
│   │   └── store.go              # Store arayüzü ve thread-safe MemoryStore
│   ├── payment/
│   │   ├── payer.go              # Payer arayüzü, BasePayer (embedding) ve Registry
│   │   ├── card.go               # CreditCard (BasePayer gömülü)
│   │   ├── bank.go               # BankTransfer (BasePayer gömülü)
│   │   └── wallet.go             # Wallet (BasePayer gömülü, mutex korumalı bakiye)
│   ├── processor/
│   │   ├── validator.go          # Sipariş doğrulama kuralları (FR-6, FR-7)
│   │   └── engine.go             # Worker pool, timeout, panic/recover, graceful shutdown
│   ├── storage/
│   │   ├── json.go               # JSON okuma/yazma işlemleri (os + encoding/json)
│   │   └── logger.go             # Zaman damgalı satır ekleyen dosya logger'ı
│   └── cli/
│       └── menu.go               # Numaralı metin menüsü (FR-19, FR-20)
└── data/
    ├── products.json             # 14 örnek ürün
    └── orders.json               # Hatalı senaryolar dahil 28 örnek sipariş
```

## Çalıştırma

Proje klasöründe:

```powershell
# Normal çalıştırma
go run ./cmd/godepo

# Veri yarışı (race detector) kontrolüyle çalıştırma
go run -race ./cmd/godepo

# Derleyip .exe olarak çalıştırma
go build -o godepo.exe ./cmd/godepo
.\godepo.exe
```

## Ortam Değişkenleri (FR-16)

| Değişken | Varsayılan | Açıklama |
| --- | --- | --- |
| `GODEPO_WORKERS` | `4` | Eşzamanlı worker goroutine sayısı (> 0) |
| `GODEPO_QUEUE_SIZE` | `16` | Tamponlu sipariş ve sonuç kanalı boyutu (> 0) |
| `GODEPO_TIMEOUT_MS` | `500` | Sipariş başına zaman aşımı süresi, ms (> 0) |
| `GODEPO_PRODUCTS_FILE` | `data/products.json` | Ürün giriş JSON dosyası |
| `GODEPO_ORDERS_FILE` | `data/orders.json` | Sipariş giriş JSON dosyası |
| `GODEPO_OUTPUT_DIR` | `output` | Güncel stok ve rapor çıktı dizini |
| `GODEPO_LOG_FILE` | `output/orders.log` | Zaman damgalı sipariş log dosyası |
| `GODEPO_LOW_STOCK` | `5` | Düşük stok uyarı eşiği (>= 0) |
| `GODEPO_WALLET_BALANCE` | `5000` | Başlangıç cüzdan bakiyesi, TL (>= 0) |

Örnek (PowerShell):

```powershell
$env:GODEPO_WORKERS=6
$env:GODEPO_TIMEOUT_MS=400
go run ./cmd/godepo
```

Örnek (CMD):

```cmd
set GODEPO_WORKERS=6
set GODEPO_TIMEOUT_MS=400
go run ./cmd/godepo
```

## Örnek Hatalı Sipariş Senaryoları (`data/orders.json`)

- `ORD-005`, `ORD-022`: Yetersiz cüzdan bakiyesi
- `ORD-006`: Boş sipariş
- `ORD-007`, `ORD-008`: Sıfır / negatif adet
- `ORD-009`: Bilinmeyen ürün ID (`P999`)
- `ORD-010`: Bilinmeyen ödeme yöntemi (`crypto`)
- `ORD-011`: 10'dan fazla farklı ürün (11 kalem)
- `ORD-012`: Yetersiz stok
- `ORD-013`, `ORD-028`: Zaman aşımı (`simulate_delay_ms`)
- `ORD-014`: Panik izolasyonu (`simulate_panic`)

## Çıktı Dosyaları

Siparişler işlendiğinde `output/` (veya `GODEPO_OUTPUT_DIR`) altında şu dosyalar oluşturulur:

- `updated_products.json`: Güncel ürün stokları
- `summary_report.json`: Tamamlanan, başarısız ve zaman aşımına uğrayan sipariş sayıları, toplam ve kategori bazında ciro, hata nedenleri ve sipariş detayları
- `orders.log`: İşlenen her sipariş için zaman damgalı tek satır kayıt

## Kalite Kontrolleri

```powershell
gofmt -l .
go vet ./...
```

## Kaynaklar

- Official Go Documentation: https://go.dev/doc/
- Go Standard Library Reference: https://pkg.go.dev/std
- Go by Example: https://gobyexample.com/
