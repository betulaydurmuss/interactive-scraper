package main

import (
	"fmt"
	"log"
	"os"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/betulaydurmuss/interactive-scraper/models"
	"github.com/betulaydurmuss/interactive-scraper/scraper"
)

var db *gorm.DB

func main() {
log.Println("[SYSTEM] Uygulama başlatılıyor...")

dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
	os.Getenv("DB_HOST"),
	os.Getenv("DB_USER"),
	os.Getenv("DB_PASSWORD"),
	os.Getenv("DB_NAME"),
	os.Getenv("DB_PORT"),
)

log.Println("[DATABASE] Veritabanına bağlanılıyor...")
var err error
db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
	log.Fatalf("[FATAL] Veritabanına bağlanılamadı: %v\n", err)
}
log.Println("[DATABASE] Veritabanı bağlantısı başarılı")

log.Println("[DATABASE] Tablolar oluşturuluyor/güncelleniyor...")
db.AutoMigrate(&models.ScrapedPost{}, &models.UrgentKeyword{}, &models.User{})
log.Println("[DATABASE] Tablo migrasyonu tamamlandı")

seedDemoData()
log.Println("[SCRAPER] Scraper motoru arka planda başlatılıyor...")
go scraper.StartScraping(db)
engine := html.New("./web/templates", ".html") 
app := fiber.New(fiber.Config{
	Views: engine,
	DisableStartupMessage: false,
})

log.Println("[WEB] Web sunucusu yapılandırılıyor...")

app.Static("/static", "./web/static")

app.Get("/", func(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{})
})

app.Post("/login", func(c *fiber.Ctx) error {
	user := c.FormValue("username")
	pass := c.FormValue("password")

if user == "admin" && pass == "admin" {
log.Printf("[AUTH] Başarılı giriş: %s | IP: %s\n", user, c.IP())
return c.Redirect("/dashboard")
}
log.Printf("[AUTH] Başarısız giriş denemesi: %s | IP: %s\n", user, c.IP())
return c.Render("login", fiber.Map{"Error": "Hatalı kullanıcı adı veya şifre!"})
})

app.Get("/dashboard", func(c *fiber.Ctx) error {
var posts []models.ScrapedPost
db.Find(&posts)

totalPosts := len(posts)
urgentCount := 0
criticalCount := 0

threatData := make(map[string]int)
threatCategories := []string{"CombList", "DataLeak", "Scam", "Fraud", "Other"}
for _, cat := range threatCategories {
threatData[cat] = 0
}

levelData := make(map[string]int)
levels := []string{"Critical", "High", "Medium", "Low"}
for _, level := range levels {
	levelData[level] = 0
}

for _, p := range posts {
if p.IsUrgent {
	urgentCount++
}
if p.IsCritical {
	criticalCount++
}
threatData[p.ThreatCategory]++
levelData[p.ThreatLevel]++
}

return c.Render("dashboard", fiber.Map{
"Page":         "dashboard",
"Total":        totalPosts,
"Urgent":       urgentCount,
"Critical":     criticalCount,
"ThreatData":   threatData,
"LevelData":    levelData,
})
})

app.Get("/category/:name", func(c *fiber.Ctx) error {
catName := c.Params("name")
var posts []models.ScrapedPost

if catName == "All" {
db.Order("priority desc, date desc").Find(&posts)
} else {
db.Where("threat_category = ?", catName).Order("priority desc, date desc").Find(&posts)
}

return c.Render("category", fiber.Map{
"Page":     "categories",
"Category": catName,
"Posts":    posts,
})
})

app.Get("/post/:id", func(c *fiber.Ctx) error {
id := c.Params("id")
var post models.ScrapedPost
	
if err := db.First(&post, id).Error; err != nil {
return c.Status(404).SendString("Post not found")
}
	
return c.Render("post_detail", fiber.Map{
"Post": post,
})
})

app.Get("/urgent-settings", func(c *fiber.Ctx) error {
var keywords []models.UrgentKeyword
db.Order("id asc").Find(&keywords)
return c.Render("urgent_settings", fiber.Map{
"Page":     "urgent",
"Keywords": keywords,
})
})

app.Post("/urgent-settings/update", func(c *fiber.Ctx) error {
ids := c.Request().PostArgs().PeekMulti("ids[]")
keywords := c.Request().PostArgs().PeekMulti("keywords[]")

for i := 0; i < len(ids); i++ {
	id := string(ids[i])
	keyword := string(keywords[i])
	
	if keyword != "" {
		if err := db.Model(&models.UrgentKeyword{}).Where("id = ?", id).Update("keyword", keyword).Error; err != nil {
			log.Printf("[ERROR] Anahtar kelime güncellenirken hata: %v\n", err)
		} else {
			log.Printf("[KEYWORD] Anahtar kelime güncellendi: ID=%s, Yeni değer=%s\n", id, keyword)
		}
	}
}
return c.Redirect("/urgent-settings")
})

app.Post("/urgent-settings/add", func(c *fiber.Ctx) error {
kw := c.FormValue("keyword")
if kw != "" {
if err := db.Create(&models.UrgentKeyword{Keyword: kw}).Error; err != nil {
log.Printf("[ERROR] Anahtar kelime eklenirken hata: %v\n", err)
} else {
log.Printf("[KEYWORD] Yeni acil anahtar kelime eklendi: %s\n", kw)
}
}
return c.Redirect("/urgent-settings")
})

app.Post("/urgent-settings/delete/:id", func(c *fiber.Ctx) error {
id := c.Params("id")
if err := db.Delete(&models.UrgentKeyword{}, id).Error; err != nil {
log.Printf("[ERROR] Anahtar kelime silinirken hata: %v\n", err)
} else {
log.Printf("[KEYWORD] Acil anahtar kelime silindi: ID=%s\n", id)
}
return c.Redirect("/urgent-settings")
})

log.Println("[WEB] Tüm route'lar yapılandırıldı")
log.Println("[WEB] Sunucu başlatılıyor: http://0.0.0.0:3000")
log.Fatal(app.Listen(":3000"))
}

func seedDemoData() {
var count int64
db.Model(&models.ScrapedPost{}).Count(&count)

if count == 0 {
log.Println("[DATABASE] Veritabanı boş, demo anahtar kelimeler yükleniyor...")

keywords := []string{"Data", "Leak", "Turk", "Turkish ID", "combolist", "scam"}
for _, k := range keywords {
db.Create(&models.UrgentKeyword{Keyword: k})
}

log.Printf("[DATABASE] %d adet demo anahtar kelime yüklendi\n", len(keywords))
} else {
log.Printf("[DATABASE] Veritabanında %d kayıt mevcut\n", count)
}
}