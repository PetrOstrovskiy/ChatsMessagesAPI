package cmd

import (
	"github.com/go-chi/chi/v5"
	"net/http"
)

func main() {
	r := chi.NewRouter()

	r.Post("/chats", chatHandler.CreateChat)
	r.Get("/chats/{id}", chatHandler.GetChat)
	r.Delete("/chats/{id}", chatHandler.DeleteChat)
	r.Post("/chats/{id}/messages", chatHandler.CreateMessage)

	http.ListenAndServe(":8080", r)
}
