package scraper

import (
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
	"github.com/gocolly/colly/v2"
	"gorm.io/gorm"
	"github.com/betulaydurmuss/interactive-scraper/models"
)

type ForumInfo struct {
	Category string
	Name     string
}

var targetLinks = map[string]ForumInfo{
	"http://darknet4hesphksgbp23qokr2viu3hbfn2pr5kkkrmuxwtvvqa43a4id.onion/": {Category: "Market", Name: "DarkNetArmy"},
	"http://hellccam72ck3wajux74nordnnx6aoj5odun2bqnt6vggfz5nca4noyd.onion/": {Category: "Finance", Name: "Hell Forum"}, 
	"http://darkbayx7a4sosoo4hqvoljqelgkusjlrqmt237ls6hndbplmel55oad.onion/": {Category: "Market", Name: "DarkBay"},
	"http://cryptbbtg65gibadeeo2awe3j7s6evg7eklserehqr4w4e2bis5tebid.onion/": {Category: "Finance", Name: "CryptBB"}, 
	"http://aniozgjggq2pzxznogrlpoioks7iu3emj6bwebz3yptl4pkoukzd6kid.onion/": {Category: "Other", Name: "GhostHub"},
	"http://suprbaydvdcaynfo4dgdzgxb4zuso7rftlil5yg5kqjefnw4wq4ulcad.onion/": {Category: "Market", Name: "SurpBay"},
	"http://bizzle7qdloigdiiqionusf7dfw6tmrqhtjwkjviwtjmwovphqftvaid.onion/": {Category: "Other", Name: "Bizzle"},
	"http://bbzzzsvqcrqtki6umym6itiixfhni37ybtt7mkbjyxn2pgllzxf2qgyd.onion/": {Category: "Other", Name: "Breaking Bad"},
	"http://frenchwltobamdhyq5y2egezkbnz53ws5kaa6wnscildhnegdw5nhsyd.onion/": {Category: "Market", Name: "French World Market"},
	"http://zeglvblgmjnhlyemoprsqi5sx647jzil52fwjr4jerdmhpu5mso6yeyd.onion/": {Category: "Other", Name: "Elite Carding University"},
	"http://trusmmr4lwmhgn6bc4aqzi3zhniigifcibbj5habkghbspaztociltqd.onion/": {Category: "Other", Name: "Trustpilot"},
	"http://scamm5vsicdmjwh63gnedmdyytrjgd2mzhpraarh7q2ybjacslqomkid.onion/": {Category: "Scam", Name: "Scam&Honest list of tor"},    
	"http://6egcglabqttlmsgjzeko4ie6hgo7wjqvmaydxbtkyybr6qeuf3yye6ad.onion/": {Category: "Weapons", Name: "Firearms 72"},
	"http://firearmh73frrpeene3bbbdpxj3pgac3yvxafqve2jss3yt6uk4sjfid.onion/": {Category: "Weapons", Name: "Black Market"}, 
	"http://rmoneyk6ykahdlhupc2migborsldthiungvwvdlosak2oe5dypxnkyad.onion/": {Category: "Finance", Name: "Robot money"}, 
	"http://rainb7y3rdcwymvkrfa3nbxzu6biwwxfadoir3ahgusraiyn4k7ahmyd.onion/": {Category: "Market", Name: "Rainbow market"},
	"http://deepqelxz6iddqi5obzla2bbwh5ssyqqobxin27uzkr624wtubhto3ad.onion/": {Category: "Wiki", Name: "Deep Links Dump"},
	"http://wiki6dtqpuvwtc5hopuj33eeavwa6sik7sy57cor35chkx5nrbmmolqd.onion/": {Category: "Wiki", Name: "Trust wiki"},
	"http://mega63r2b5ijs6z2xbdhxmr4ot54k3sgtyrijt4ij2z3zr64ihmmcbad.onion/": {Category: "Wiki", Name: "Megalinks"},
	"http://w4ljqtyjnxinknz4hszn4bsof7zhfy5z2h4srfss4vvkoikiwz36o3id.onion/": {Category: "Other", Name: "Shadow Forum"},
	"http://twcd7fo4eepxznx7vajl5njkfpkz3g3z6qhynffcy3hb6n42dov2omid.onion/": {Category: "Other", Name: "Anonymous Hackers"},
	"https://dreadytofatroptsdj6io7l3xptbet6onoyno2yv7jicoxknyazubrad.onion/": {Category: "Other", Name: "Dread"},
	"http://torbuy4iw7eghmdkpllz2tjvphtsey6a47mn2mjsmcii4vlv3wr2csqd.onion/": {Category: "Market", Name: "TorBuy"},
	"http://uquroyobsaquslaunwkz6bmc3wutpzvwe7mv62xeq64645a57bugnsyd.onion/": {Category: "Wiki", Name: "Wiki Page"},
	"http://trocadupz35kdyzgqpadqor4jk7u4lmbo2cnvb47qiqfibrb77ywjiyd.onion/": {Category: "Finance", Name: "Trocador app"},
	"http://rambleeeqrhty6s5jgefdfdtc6tfgg4jj6svr4jpgk4wjtg3qshwbaad.onion/": {Category: "Other", Name: "Ramble"},
	"http://crdprondzi3hijq5xaen67qcwotoc6e43hqvrauxgke3t766pjdoe5ad.onion/": {Category: "Finance", Name: "crdPro"},
}

func StartScraping(db *gorm.DB) {
log.Println("[SCRAPER] Scraping motoru başlatılıyor...")
torProxy := "socks5://tor_service:9050" 
proxyURL, err := url.Parse(torProxy)
if err != nil {
	log.Printf("[ERROR] Tor Proxy URL hatası: %v\n", err)
	return
}
log.Println("[SCRAPER] TOR Proxy bağlantısı hazır:", torProxy)

c := colly.NewCollector(
colly.IgnoreRobotsTxt(), 
)
c.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
c.WithTransport(&http.Transport{
Proxy: http.ProxyURL(proxyURL),
})

c.SetRequestTimeout(60 * time.Second)
	
c.OnHTML("html", func(e *colly.HTMLElement) {
siteUrl := e.Request.URL.String()
		
title := e.ChildText("title")
if title == "" {
title = e.ChildText("h1")
}
if title == "" {
title = "No Title Found" 
}

content := e.ChildAttr("meta[name=description]", "content")
if content == "" {
content = e.ChildText("p") 
}
if len(content) > 200 {
content = content[:200] + "..."
}
if content == "" {
content = "Özet bilgi mevcut değil"
}

forumCategory := "Other"
forumName := "Unknown Forum"
for target, info := range targetLinks {
if strings.Contains(siteUrl, target) || strings.Contains(target, siteUrl) {
forumCategory = info.Category
forumName = info.Name
break
}
}

threatCategory := detectThreatCategory(title, content)
recordCount := extractRecordCount(content)
dataTypes := detectDataTypes(content)
country := detectCountry(title, content)
tags := extractTags(title, content, threatCategory, country)

threatScore := calculateThreatScore(title, content, recordCount)
threatLevel := calculateThreatLevel(threatScore)
priority := threatScore

isCritical := threatScore >= 8
isUrgent := checkUrgent(db, title + " " + content) || isCritical

post := models.ScrapedPost{
Title:           title,
Content:         content,
ForumName:       forumName,
ForumCategory:   forumCategory,
SourceUrl:       siteUrl,
ThreatCategory:  threatCategory,
ThreatLevel:     threatLevel,
Tags:            tags,
RecordCount:     recordCount,
DataTypes:       dataTypes,
AffectedCountry: country,
IsCritical:      isCritical,
IsUrgent:        isUrgent,
Priority:        priority,
Date:            time.Now(),
CreatedAt:       time.Now(),
UpdatedAt:       time.Now(),
}

var exists int64
db.Model(&models.ScrapedPost{}).Where("source_url = ?", siteUrl).Count(&exists)
if exists == 0 {
	if err := db.Create(&post).Error; err != nil {
	log.Printf("[ERROR] Veritabanına kayıt eklenirken hata: %v\n", err)
} else {
	log.Printf("[SUCCESS] Yeni tehdit kaydedildi: %s | Kategori: %s | Seviye: %s | Puan: %d\n", 
	title, threatCategory, threatLevel, priority)
}
} else {
	log.Printf("[INFO] Kayıt zaten mevcut, atlanıyor: %s\n", siteUrl)
}
})

c.OnError(func(r *colly.Response, err error) {
log.Printf("[ERROR] Scraping hatası - URL: %s | Hata: %v | Status: %d\n", 
r.Request.URL, err, r.StatusCode)
})

c.OnRequest(func(r *colly.Request) {
log.Printf("[REQUEST] Taranıyor: %s\n", r.URL.String())
})

log.Printf("[SCRAPER] TOR üzerinden %d forum taranacak\n", len(targetLinks))
successCount := 0
errorCount := 0

for link, info := range targetLinks {
log.Printf("[SCRAPER] Forum: %s (%s) - Kategori: %s\n", info.Name, link, info.Category)
if err := c.Visit(link); err != nil {
	log.Printf("[ERROR] Forum erişim hatası: %s - %v\n", info.Name, err)
	errorCount++
} else {
	successCount++
}
time.Sleep(2 * time.Second) 
}

log.Printf("[SCRAPER] Tarama tamamlandı | Başarılı: %d | Hatalı: %d | Toplam: %d\n", 
successCount, errorCount, len(targetLinks))
}

func checkUrgent(db *gorm.DB, text string) bool {
var keywords []models.UrgentKeyword
db.Find(&keywords)

text = strings.ToLower(text)
for _, k := range keywords {
if strings.Contains(text, strings.ToLower(k.Keyword)) {
return true
}
}
return false
}