package scraper

import (
	"encoding/json"
	"log"
	"regexp"
	"strconv"
	"strings"
)


func detectThreatCategory(title, content string) string {
	text := strings.ToLower(title + " " + content)
	
category := "Other"
	
if containsAny(text, "combo", "combolist", "user:pass", "username:password") {
	category = "CombList"
} else if containsAny(text, "database", "dump", "leak", "breach", "data leak", "db dump") {
	category = "DataLeak"
} else if containsAny(text, "scam", "phishing", "fake", "fraud alert") {
	category = "Scam"
} else if containsAny(text, "credit card", "cvv", "fullz", "cc", "carding") {
	category = "Fraud"
}
	
log.Printf("[ANALYZER] Kategori belirlendi: %s\n", category)
return category
}

func calculateThreatLevel(score int) string {
	if score >= 8 {
	return "Critical"
} else if score >= 6 {
	return "High"
} else if score >= 4 {
	return "Medium"
}
	return "Low"
}

func calculateThreatScore(title, content string, recordCount int) int {
score := 0
text := strings.ToLower(title + " " + content)
	
if containsAny(text, "combo", "combolist") {
	score += 3
	log.Println("[ANALYZER] +3 puan: Combo/Combolist tespit edildi")
}
if containsAny(text, "database", "dump", "leak", "breach") {
	score += 4
	log.Println("[ANALYZER] +4 puan: Database/Leak tespit edildi")
}
if containsAny(text, "turkish", "turkey", "turk", "türk") {
	score += 2
	log.Println("[ANALYZER] +2 puan: Türkiye ile ilgili tehdit")
}
if containsAny(text, "credit card", "cvv", "fullz") {
	score += 3
	log.Println("[ANALYZER] +3 puan: Finansal veri tespit edildi")
}
	
if recordCount > 1000000 {
	score += 3
	log.Printf("[ANALYZER] +3 puan: Büyük ölçekli sızıntı (%d kayıt)\n", recordCount)
} else if recordCount > 100000 {
	score += 2
	log.Printf("[ANALYZER] +2 puan: Orta ölçekli sızıntı (%d kayıt)\n", recordCount)
} else if recordCount > 10000 {
	score += 1
	log.Printf("[ANALYZER] +1 puan: Küçük ölçekli sızıntı (%d kayıt)\n", recordCount)
}
	
if containsAny(text, "new", "fresh", "2024", "2025", "2026", "latest") {
	score += 1
	log.Println("[ANALYZER] +1 puan: Güncel veri")
}
	
if score > 10 {
	score = 10
}
	
log.Printf("[ANALYZER] Toplam tehdit puanı: %d/10\n", score)
return score
}

func extractRecordCount(content string) int {
	patterns := []string{
		`(\d+)\s*[kK]`,           
		`(\d+)\s*[mM]`,          
		`(\d+)\s*million`,        
		`(\d+)\s*thousand`,       
		`(\d+)\s*records?`,       
		`(\d+)\s*lines?`,         
		`(\d+)\s*accounts?`,      
	}
	
for _, pattern := range patterns {
re := regexp.MustCompile(pattern)
matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
num, _ := strconv.Atoi(matches[1])
	if strings.Contains(strings.ToLower(matches[0]), "m") || strings.Contains(strings.ToLower(matches[0]), "million") {
	return num * 1000000
}
	if strings.Contains(strings.ToLower(matches[0]), "k") || strings.Contains(strings.ToLower(matches[0]), "thousand") {
	return num * 1000
}
	return num
}
}
	
	return 0
}

func detectDataTypes(content string) string {
text := strings.ToLower(content)
types := []string{}
	
	if containsAny(text, "email", "e-mail", "mail") {
	types = append(types, "email")
}
	if containsAny(text, "password", "pass", "pwd") {
	types = append(types, "password")
}
	if containsAny(text, "phone", "mobile", "telephone") {
	types = append(types, "phone")
}
	if containsAny(text, "credit card", "cc", "card number") {
	types = append(types, "credit_card")
}
	if containsAny(text, "ssn", "social security", "id number") {
	types = append(types, "id_number")
}
	if containsAny(text, "address", "location") {
	types = append(types, "address")
}
	
	if len(types) == 0 {
	return "unknown"
}
	
	return strings.Join(types, ", ")
}

func detectCountry(title, content string) string {
text := strings.ToLower(title + " " + content)
	
	countries := map[string]string{
		"turkey":  "TR",
		"turkish": "TR",
		"turk":    "TR",
		"türk":    "TR",
		"usa":     "US",
		"us":      "US",
		"america": "US",
		"uk":      "GB",
		"britain": "GB",
		"germany": "DE",
		"france":  "FR",
		"russia":  "RU",
		"china":   "CN",
		"india":   "IN",
	}
	
for keyword, code := range countries {
	if strings.Contains(text, keyword) {
	return code
}
}
	
	return "Unknown"
}

func extractTags(title, content, threatCategory, country string) string {
tags := []string{}
text := strings.ToLower(title + " " + content)
	
tags = append(tags, strings.ToLower(threatCategory))
	
	if country != "Unknown" {
	tags = append(tags, strings.ToLower(country))
}
	
	if containsAny(text, "combo", "combolist") {
	tags = append(tags, "combo")
}
	if containsAny(text, "database", "db") {
	tags = append(tags, "database")
}
	if containsAny(text, "2024", "2025") {
	tags = append(tags, "recent")
}
	if containsAny(text, "credit card", "cc") {
	tags = append(tags, "financial")
}
	
jsonTags, _ := json.Marshal(tags)
return string(jsonTags)
}

func containsAny(text string, keywords ...string) bool {
	for _, keyword := range keywords {
	if strings.Contains(text, keyword) {
	return true
}
}
return false
}
