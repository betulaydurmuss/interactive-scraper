package models

import (
	"time"
)

type ScrapedPost struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `json:"title"`
	Content   string         `gorm:"type:text" json:"content"` 
	
	ForumName     string     `json:"forum_name"`
	ForumCategory string     `json:"forum_category"` 
	SourceUrl     string     `json:"source_url"`
	
	ThreatCategory string    `json:"threat_category"` 
	ThreatLevel    string    `json:"threat_level"`    
	Tags           string    `gorm:"type:text" json:"tags"` 
	
	RecordCount     int      `json:"record_count"`
	DataTypes       string   `json:"data_types"`
	AffectedCountry string   `json:"affected_country"`
	
	IsCritical bool         `json:"is_critical"`
	IsUrgent   bool         `json:"is_urgent"` 
	Priority   int          `json:"priority"` 
	
	Date      time.Time      `json:"date"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type UrgentKeyword struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Keyword string `gorm:"unique;not null" json:"keyword"` 
}

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique"`
	Password string
}