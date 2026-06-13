package main

import (
	"log"
	"net/http"
	"polls/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware_cust)

	r.Post("/polls", handlers.CreatePol)
	r.Get("/polls", handlers.GetAllPoll)
	r.Get("/polls/{id}", handlers.GetById)
	r.Post("/polls/{id}/vote", handlers.PollVote)
	r.Get("/polls/{id}/results", handlers.GetPollResult)
	r.Delete("/polls/{id}", handlers.RemovePoll)

	log.Println("Сервер :8080 стартовал")
	http.ListenAndServe(":8080", r)
}

func middleware_cust(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		log.Println(r.Method, r.URL)

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		log.Println("Статус ответа: ", ww.Status())

	}) 
	
}