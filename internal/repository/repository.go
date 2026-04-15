package repository

import (
	"ChatsMessagesAPI/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	CreateChat(chat *models.Chat) (*models.Chat, error)
	CreateMessage(chatId int, message *models.Message) (*models.Message, error)
	GetChat(chatID int, limit int) (*models.Chat, error)
	DeleteChat(chatID int) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateChat(chat *models.Chat) (*models.Chat, error) {
	if err := r.db.Create(chat).Error; err != nil {
		return nil, err
	}
	return chat, nil
}

func (r *repository) CreateMessage(chatId int, message *models.Message) (*models.Message, error) {
	message.ChatId = chatId
	if err := r.db.Create(message).Error; err != nil {
		return nil, err
	}
	return message, nil
}

func (r *repository) GetChat(chatID int, limit int) (*models.Chat, error) {
	// 1. Получаем сам чат
	var chat models.Chat
	if err := r.db.First(&chat, chatID).Error; err != nil {
		return nil, err
	}

	// 2. Получаем последние N сообщений
	var messages []models.Message
	if err := r.db.Where("chat_id = ?", chatID).Order("created_at DESC").Limit(limit).Find(&messages).Error; err != nil {
		return nil, err
	}

	chat.Messages = messages
	return &chat, nil
}

func (r *repository) DeleteChat(chatID int) error {
	if err := r.db.Delete(&models.Chat{}, chatID).Error; err != nil {
		return err
	}
	return nil
}
