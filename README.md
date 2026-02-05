# Interactive Scraper 

## Proje Açıklaması

Bu proje, Dark Web forumlarından toplanan tehdit istihbaratı verilerinin analiz edilmesi ve görselleştirilmesi için geliştirilmiş bir web tabanlı yönetim panelidir. Sistem, TOR ağı üzerinden çeşitli dark web kaynaklarını tarayarak, potansiyel siber tehditleri tespit eder, kategorize eder ve analistlere görsel bir arayüz üzerinden sunar.


## Kullanılan Teknolojiler

### Backend
- **Go (Golang)**: Ana programlama dili
- **Fiber v2**: Web framework
- **GORM**: ORM (Object-Relational Mapping)
- **Colly v2**: Web scraping kütüphanesi
- **PostgreSQL**: Veritabanı

### Frontend
- **HTML5/CSS3**: Arayüz tasarımı
- **JavaScript**: İstemci tarafı etkileşimler
- **Chart.js**: Veri görselleştirme
- **Font Awesome**: İkonlar

### Infrastructure
- **Docker & Docker Compose**: Containerization
- **TOR Network**: Anonim web scraping
- **Alpine Linux**: Hafif container imajları

## Docker ile Çalıştırma

### Gereksinimler
- Docker (v20.10+)
- Docker Compose (v2.0+)

### Kurulum ve Çalıştırma

1. Projeyi klonlayın veya indirin
2. Proje dizinine gidin
3. Tek komutla tüm servisleri başlatın:

```bash
docker-compose up --build
```

Bu komut şunları yapacaktır:
- TOR proxy servisini başlatır (Port: 9050)
- PostgreSQL veritabanını başlatır (Port: 5432)
- Go uygulamasını derler ve başlatır (Port: 3000)
- Scraper motorunu otomatik olarak çalıştırır

### Erişim

Uygulama başarıyla başladıktan sonra:
- **Web Arayüzü**: http://localhost:3000
- **Varsayılan Kullanıcı Adı**: admin
- **Varsayılan Şifre**: admin

### Durdurma

```bash
docker-compose down
```

Veritabanı verilerini de silmek için:
```bash
docker-compose down -v
```

## Başlık Üretim Mantığı

Sistem, toplanan her içerik için otomatik olarak başlık oluşturur. Başlık üretim süreci şu adımları takip eder:

### 1. Öncelik Sırası
- İlk olarak sayfanın `<title>` etiketi kontrol edilir
- Eğer title yoksa veya boşsa, `<h1>` etiketi kullanılır
- Her ikisi de yoksa "No Title Found" olarak işaretlenir

### 2. İçerik Özeti
- Sayfa içeriğinden meta description veya ilk paragraf alınır
- İçerik 200 karakterle sınırlandırılır
- Ham veri kaydedilmez, sadece özet bilgi tutulur

### 3. Neden Bu Yöntem?
- **Hız**: Sayfa yapısından doğrudan bilgi alınır
- **Güvenilirlik**: HTML standartlarına uygun
- **Etik**: Ham veri kaydedilmez, sadece genel bilgi
- **Verimlilik**: Minimum işlem gücü gerektirir

## Tehdit Analiz Sistemi

### Kategori Belirleme

Sistem, içeriği analiz ederek otomatik olarak 5 ana kategoriye ayırır:

#### 1. CombList
**Tanım**: Kullanıcı adı ve şifre kombinasyonları içeren listeler

**Tespit Kriterleri**:
- "combo", "combolist", "user:pass", "username:password" anahtar kelimeleri

**Analist İçin Önemi**: Kimlik bilgisi sızıntıları, hesap ele geçirme saldırılarının göstergesidir.

#### 2. DataLeak
**Tanım**: Veritabanı sızıntıları ve veri ihlalleri

**Tespit Kriterleri**:
- "database", "dump", "leak", "breach", "data leak", "db dump" anahtar kelimeleri

**Analist İçin Önemi**: Kurumsal veri ihlallerini tespit eder, etkilenen sistemleri belirlemeye yardımcı olur.

#### 3. Scam
**Tanım**: Dolandırıcılık ve phishing girişimleri

**Tespit Kriterleri**:
- "scam", "phishing", "fake", "fraud alert" anahtar kelimeleri

**Analist İçin Önemi**: Sosyal mühendislik saldırılarını ve dolandırıcılık kampanyalarını izler.

#### 4. Fraud
**Tanım**: Finansal dolandırıcılık ve kredi kartı bilgileri

**Tespit Kriterleri**:
- "credit card", "cvv", "fullz", "cc", "carding" anahtar kelimeleri

**Analist İçin Önemi**: Finansal suçları ve ödeme kartı dolandırıcılığını takip eder.

#### 5. Other
**Tanım**: Diğer tüm tehdit türleri

**Analist İçin Önemi**: Kategorize edilemeyen yeni tehdit türlerini keşfetmeye yardımcı olur.

### Kritiklik Puanlama Sistemi

Sistem, 0-10 arası bir tehdit skoru hesaplar:

#### Puanlama Faktörleri

| Faktör | Puan | Açıklama |
|--------|------|----------|
| Combo/Combolist | +3 | Kimlik bilgisi sızıntısı |
| Database/Leak | +4 | Veritabanı ihlali |
| Türkiye ile ilgili | +2 | Yerel tehdit |
| Kredi kartı bilgisi | +3 | Finansal risk |
| 1M+ kayıt | +3 | Büyük ölçekli sızıntı |
| 100K-1M kayıt | +2 | Orta ölçekli sızıntı |
| 10K-100K kayıt | +1 | Küçük ölçekli sızıntı |
| Güncel veri (2024-2025) | +1 | Taze tehdit |

#### Tehdit Seviyeleri

- **Critical (8-10 puan)**: Acil müdahale gerektirir
- **High (6-7 puan)**: Yüksek öncelikli takip
- **Medium (4-5 puan)**: Orta öncelikli izleme
- **Low (0-3 puan)**: Düşük riskli, bilgilendirme amaçlı

## Dashboard Özellikleri ve Analist Faydaları

### 1. İstatistik Kartları

#### Toplam Tehdit Sayısı
**Gösterge**: Sistemde kayıtlı toplam tehdit sayısı

#### Kritik Tehdit Sayısı
**Gösterge**: 8+ puan alan tehditler

#### Acil Uyarı Sayısı
**Gösterge**: Özel anahtar kelimeler içeren tehditler

#### İzlenen Forum Sayısı
**Gösterge**: Aktif olarak taranan kaynak sayısı

### 2. Kategori Dağılım Grafiği (Bar Chart)

**Gösterilen Veri**: Her kategorideki tehdit sayısı


### 3. Tehdit Seviyesi Analizi 

**Gösterilen Veri**: Critical, High, Medium, Low dağılımı

**Örnek Kullanım**: Eğer Critical oranı %30'u geçiyorsa, ek kaynak tahsisi gerekebilir.

### 4. Kategori Sayfaları

**Özellikler**:
- Filtrelenmiş tehdit listeleri
- Arama fonksiyonu
- Öncelik sıralaması
- Sayfalama

### 5. Detay Sayfası

**Gösterilen Bilgiler**:
- Tam başlık ve özet
- Kaynak bilgileri
- Tehdit değerlendirmesi
- Etkilenen ülke
- Veri türleri
- Kayıt sayısı

### 6. Acil Anahtar Kelime Yönetimi

**Özellik**: Özel anahtar kelimeler tanımlama

**Örnek Kullanım**: Bir banka "visa", "mastercard", "swift" gibi kelimeler ekleyerek finansal tehditleri önceliklendirebilir.

## Güvenlik ve Etik Kurallar

### Veri Toplama Politikası

✅ **İzin Verilen**:
- Sayfa başlıkları
- Genel açıklamalar
- Meta bilgiler
- Kategori bilgileri

❌ **Yasak**:
- Ham veri indirme
- Kişisel bilgi kaydetme
- Hassas veri saklama
- Gerçek kullanıcı verileri

### Anonimlik

- Tüm scraping işlemleri TOR ağı üzerinden yapılır
- IP adresi gizlenir
- Kullanıcı anonimliği korunur

## Sistem Mimarisi

```
┌─────────────────┐
│   Web Browser   │
│  (localhost:3000)│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Fiber Web App  │
│   (Go/Fiber)    │
└────────┬────────┘
         │
    ┌────┴────┐
    │         │
    ▼         ▼
┌─────────┐ ┌──────────┐
│PostgreSQL│ │ Scraper  │
│   DB     │ │  Engine  │
└──────────┘ └────┬─────┘
                  │
                  ▼
            ┌──────────┐
            │TOR Proxy │
            │ (Port    │
            │  9050)   │
            └────┬─────┘
                 │
                 ▼
          ┌─────────────┐
          │  Dark Web   │
          │   Forums    │
          └─────────────┘
```

## Hata Yönetimi

Sistem, aşağıdaki hata durumlarında çalışmaya devam eder:

- **TOR Bağlantı Hatası**: Log kaydedilir, diğer siteler taranmaya devam eder
- **Site Erişim Hatası**: Hata loglanır, sonraki site denenir
- **Veritabanı Hatası**: Hata mesajı gösterilir, uygulama yeniden bağlanmayı dener
- **Parsing Hatası**: Varsayılan değerler kullanılır, veri atlanmaz

## Loglama

Sistem, tüm önemli olayları loglar:

- Scraping başlangıç/bitiş zamanları
- Yeni veri eklemeleri
- Hata durumları
- Veritabanı işlemleri
- Kullanıcı aktiviteleri

Loglar konsol çıktısında görüntülenir ve Docker logs ile erişilebilir:

```bash
docker logs scraper_app
```

### Proje Yapısı

```
interactive-scraper/
├── cmd/
│   └── main.go              # Ana uygulama
├── models/
│   └── models.go            # Veri modelleri
├── scraper/
│   ├── engine.go            # Scraping motoru
│   └── analyzer.go          # Tehdit analiz sistemi
├── web/
│   ├── templates/           # HTML şablonları
│   └── static/              # CSS, JS dosyaları
├── dockerfile               # Docker imaj tanımı
├── docker-compose.yml       # Servis orkestrasyon
├── go.mod                   # Go bağımlılıkları
└── README.md               # Bu dosya

