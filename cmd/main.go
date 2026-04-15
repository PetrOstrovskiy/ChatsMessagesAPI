package main

import (
	"ChatsMessagesAPI/internal/database"
	"ChatsMessagesAPI/internal/handler"
	"ChatsMessagesAPI/internal/repository"
	"ChatsMessagesAPI/internal/service"
	"github.com/go-chi/chi/v5"
	"net/http"
)

func main() {
	database.Connect()
	database.Migrate()

	r := chi.NewRouter()

	db := database.GetDB()
	rep := repository.NewRepository(db)
	serv := service.NewService(rep)
	handl := handler.NewHandler(serv)

	r.Post("/chats/", handl.CreateChat)
	r.Post("/chats/{id}/messages/", handl.CreateMessage)
	r.Get("/chats/{id}", handl.GetChat)
	r.Delete("/chats/{id}", handl.DeleteChat)

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		return
	}
}
