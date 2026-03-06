package functions

import (
	"html/template"
	"strconv"
)

func MakePenduDrawing(livesfromcookie int) string {
	if livesfromcookie == 10 {
		return `<div class="pendu10"></div>` // you have 10 try left
	} else {
		return MakePenduDrawing(livesfromcookie+1) + `<div class="pendu` + strconv.Itoa(livesfromcookie) + `"></div><br>`
	}
}

func GetPenduDrawing(livesfromcookie int) template.HTML {
	var s = MakePenduDrawing(livesfromcookie)
	return template.HTML(s)
}
