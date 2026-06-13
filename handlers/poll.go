package handlers

import (
	"encoding/json"
	"net/http"
	"polls/models"
	"polls/storage"
	"strconv"

	"github.com/go-chi/chi/v5"
)


func CreatePol(w http.ResponseWriter, r *http.Request) {
	p := models.Poll{}
	json.NewDecoder(r.Body).Decode(&p)
	result, error := storage.Create(p)
	if error != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(error.Error()))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)
}

func GetAllPoll(w http.ResponseWriter, r *http.Request){
	p := storage.GetAll()
	if len(*p) == 0{
		w.WriteHeader(http.StatusOK)
		w.Write([]byte{})
		return
	}
	
	w.WriteHeader(http.StatusOK)
	for _, i := range *p{
		json.NewEncoder(w).Encode(i)
	}
}

func GetById(w http.ResponseWriter, r *http.Request){
	ids_st := chi.URLParam(r, "id")
	id, err := strconv.Atoi(ids_st)
	if err != nil{
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Id некорректный"))
		return
	}

	result, err := storage.GetOne(id)

	if err != nil{
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func PollVote(w http.ResponseWriter, r *http.Request){
	id_str := chi.URLParam(r, "id")
	id, err := strconv.Atoi(id_str)

	if err != nil{
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Id некорректный"))
		return
	}

	op := models.OptionInd{}
	json.NewDecoder(r.Body).Decode(&op)

	err_v := storage.Vote(id, op.Index)

	if err_v != nil{
		switch err_v.Error(){
		case "Опрос не был найден":
			w.WriteHeader(http.StatusNotFound)
		case "Индекс вышел за рамки":
			w.WriteHeader(http.StatusBadRequest)
		}
		w.Write([]byte(err_v.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Vote cast successfully!"})

}

func GetPollResult(w http.ResponseWriter, r *http.Request){
	ids_str := chi.URLParam(r ,"id")
	id, err := strconv.Atoi(ids_str)

	if err != nil{
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Id некорректный"))
		return
	}

	result, err_r := storage.GetResult(id)

	if err_r != nil{
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(err_r.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func RemovePoll(w http.ResponseWriter, r *http.Request){
	ids_str := chi.URLParam(r ,"id")
	id, err := strconv.Atoi(ids_str)

	if err != nil{
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Id некорректный"))
		return
	}

	err_rem := storage.Remove(id)

	if err_rem != nil{
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(err_rem.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Poll deleted successfully!"})
}