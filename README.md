# TOR SCRAPER v1.0

Dark Web sitelerini Tor ağı üzerinden tarayan otomasyon aracı.

## Özellikler

- ✅ YAML formatında hedef listesi desteği
- ✅ Tor SOCKS5 proxy üzerinden anonim bağlantı
- ✅ Otomatik IP doğrulama (Tor exit node kontrolü)
- ✅ Hata toleransı (dead linkler programı durdurmaz)
- ✅ HTML içerik kaydetme
- ✅ **Screenshot (Ekran Görüntüsü) desteği** 📷
- ✅ JSON ve log raporlama

## Gereksinimler

- **Go 1.21+**
- **Tor servisi** (127.0.0.1:9050 veya 9150 portunda çalışıyor olmalı)
  - Tor Browser açıkken: port 9150
  - Tor daemon olarak: port 9050
- **Google Chrome** (screenshot özelliği için, opsiyonel)

## Kurulum

```bash
# Projeyi derle
go build -o tor_scraper.exe

# veya direkt çalıştır
go run main.go
```

## Kullanım

```bash
# Varsayılan tarama (sadece HTML)
./tor_scraper.exe

# Screenshot ile tarama 📷
./tor_scraper.exe --screenshots

# Özel hedef dosyası ile
./tor_scraper.exe --targets custom_targets.yaml

# Tor doğrulamasını atla
./tor_scraper.exe --skip-verify

# Hepsi birlikte
./tor_scraper.exe --screenshots --targets custom.yaml
```

## Hedef Dosya Formatı (targets.yaml)

```yaml
targets:
  - url: "http://example.onion"
    description: "Site açıklaması"
  
  - url: "http://another.onion"
    description: "Başka bir site"
```

## Çıktılar

| Dosya | Açıklama |
|-------|----------|
| `output/*.html` | Çekilen HTML içerikleri |
| `screenshots/*.png` | Sayfa ekran görüntüleri (--screenshots ile) |
| `output/scan_results.json` | JSON formatında detaylı sonuçlar |
| `logs/scan_report.log` | İnsan-okunabilir durum raporu |

## Örnek Çıktı

```
╔════════════════════════════════════════════════════════════╗
║                    TOR SCRAPER v1.0                        ║
║         Dark Web Collection & Automation Tool              ║
╚════════════════════════════════════════════════════════════╝

[INFO] Tor proxy bağlantısı kuruluyor...
[INFO] Tor proxy bağlantısı kuruldu (127.0.0.1:9050)
[INFO] ✓ Tor bağlantısı doğrulandı! Exit IP: 185.xxx.xxx.xxx
[INFO] 10 hedef yüklendi

═══════════════════════════════════════════════════════════
                    TARAMA BAŞLIYOR                        
═══════════════════════════════════════════════════════════

[INFO] Scanning: http://example.onion -> SUCCESS (200)
[ERR]  Scanning: http://deadsite.onion -> TIMEOUT

┌─────────────────────────────────┐
│            ÖZET                 │
├─────────────────────────────────┤
│  Toplam:     10                 │
│  Başarılı:    8 ✓               │
│  Timeout:     1 ⏱               │
│  Offline:     1 ✗               │
└─────────────────────────────────┘
```

## Proje Yapısı

```
dark web 2/
├── main.go              # Ana giriş noktası
├── go.mod               # Go modül tanımı
├── targets.yaml         # Hedef listesi
├── config/
│   └── config.go        # Yapılandırma sabitleri
├── handlers/
│   ├── input.go         # YAML dosya okuma
│   ├── proxy.go         # Tor SOCKS5 proxy
│   ├── scraper.go       # İstek ve hata yönetimi
│   └── output.go        # Veri kayıt
├── output/              # HTML çıktıları
└── logs/                # Log dosyaları
```

## Güvenlik Notları

⚠️ Bu araç sadece yasal ve etik amaçlar için kullanılmalıdır.
⚠️ Tor ağı anonimlik sağlasa da %100 güvenlik garantisi vermez.
