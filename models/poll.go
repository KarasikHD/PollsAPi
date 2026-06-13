package models

type Poll struct{
	Id int 
	Question string `json:"question"`
	Options []string `json:"options"`
	Votes []int 
}

func (p Poll) Result() map[string]int {
	r := make(map[string]int)
	for i := 0; i < len(p.Options); i++{
		r[p.Options[i]] = p.Votes[i]
	}
	return r
}

type OptionInd struct{
	Index int `json:"index"`
}
