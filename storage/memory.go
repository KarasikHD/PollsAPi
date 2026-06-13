package storage

import (
	"errors"
	"polls/models"
	"strings"
)

var polls []models.Poll

var last_id int = 1

func Create(p models.Poll) (models.Poll, error){
	if p.Question == ""{
		return p, errors.New("Поле question пустое")
	}else if len(p.Options) == 0{
		return p, errors.New("Нету вариантов выборов")
	}
	
	for _, i := range p.Options{
		if len(strings.Fields(i)) == 0 {return p, errors.New("Поле одного из вопросов пустое")}
	}

	p.Id = last_id
	last_id++

	p.Votes = make([]int, len(p.Options))
	polls = append(polls, p)

	return p, nil
}

func GetAll() *[]models.Poll {
	u := &polls
	return u
}

func GetOne(id int) (models.Poll, error){
	for _, i := range polls{
		if i.Id == id{
			return i, nil
		}
	}
	e := models.Poll{}
	return e, errors.New("Опрос не был найден")
}

func Vote(id int, index int) error{
	for _,i := range polls{
		if i.Id == id{
			if index < 0 || index >= len(i.Options){
				return errors.New("Индекс вышел за рамки")
			}
			i.Votes[index]++
			return nil
		}
	}
	return errors.New("Опрос не был найден")
}

func GetResult(id int) (map[string]int, error){
	for _, i := range polls{
		if i.Id == id{
			return i.Result(), nil
		}
	}
	return map[string]int{}, errors.New("Опрос не был найден")
}

func Remove(id int) error{
	for i := range polls{
		if polls[i].Id == id{
			polls[i] = polls[len(polls) - 1]
			polls = polls[:len(polls) - 1]
			return nil
		}
	}
	return errors.New("Опрос не был найде")
}

