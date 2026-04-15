package service

import (
	"ChatsMessagesAPI/internal/models"
	"ChatsMessagesAPI/internal/repository"
	"errors"
	"strings"
)

type Service interface {
	CreateChat(title string) (*models.Chat, error)
	CreateMessage(chatID int, text string) (*models.Message, error)
	GetChat(chatID int, limit int) (*models.Chat, error)
	DeleteChat(chatID int) error
}

type service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) Service {
	return &service{repo: repo}

}

func (s *service) CreateChat(title string) (*models.Chat, error) {
	title = strings.TrimSpace(title)

	if len(title) == 0 {
		return nil, errors.New("title is empty")
	}

	if len(title) > 200 {
		return nil, errors.New("title is too long")
	}

	var chat models.Chat
	chat.Title = title

	newChat, err := s.repo.CreateChat(&chat)
	if err != nil {
		return nil, err
	}
	return newChat, nil
}

func (s *service) CreateMessage(chatID int, text string) (*models.Message, error) {
	if len(text) == 0 {
		return nil, errors.New("text is empty")
	}

	if len(text) > 5000 {
		return nil, errors.New("text is too long")
	}

	var message models.Message
	message.Text = text

	newMessage, err := s.repo.CreateMessage(chatID, &message)
	if err != nil {
		return nil, err
	}
	return newMessage, nil

}

func (s *service) GetChat(chatID int, limit int) (*models.Chat, error) {
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	chat, err := s.repo.GetChat(chatID, limit)
	if err != nil {
		return nil, err
	}
	return chat, nil
}

func (s *service) DeleteChat(chatID int) error {
	err := s.repo.DeleteChat(chatID)
	if err != nil {
		return err
	}
	return nil
}
