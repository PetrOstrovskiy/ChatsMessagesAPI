package models

import (
	"time"
)

type Chat struct {
	Id        int       `json:"id"`
	Title     string    `json:"title" gorm:"size:200;not null"`
	CreatedAt time.Time `json:"created_at"`
	Messages  []Message `json:"messages" gorm:"constraint:OnDelete:CASCADE"`
}

type Message struct {
	Id        int       `json:"id"`
	ChatId    int       `json:"chat_id" gorm:"not null;index"`
	Text      string    `json:"text" gorm:"size:5000;not null"`
	CreatedAt time.Time `json:"created_at"`
}
