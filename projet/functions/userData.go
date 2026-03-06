package functions

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	hgd "github.com/CookieG77/hangman/functions"
)

// Structure de données pour les informations du joueur
// Au départ, nous pensions utiliser le Gamedata de l'ancien projet, mais il n'était pas assez complet.

type UserData struct {
	// Stats du joueur
	Wins           int
	Loses          int
	LastConnection string

	// Stats de la partie en cours
	Word           string
	WordHidden     string
	GuessedLetters string
	Health         int
	Difficulty     int
	IsOver         bool
}

func CreateUserData(
	wins int,
	loses int,
	word string,
	wordHidden string,
	guessedLetters string,
	health int,
	difficulty int,
	isOver bool,
) UserData {
	lastConnection := time.Now().Format(time.ANSIC)
	return UserData{
		Wins:           wins,
		Loses:          loses,
		LastConnection: lastConnection,
		Word:           word,
		WordHidden:     wordHidden,
		GuessedLetters: guessedLetters,
		Health:         health,
		Difficulty:     difficulty,
		IsOver:         isOver,
	}
}

func CreateNewUserData(
	wins int,
	loses int,
	difficulty int,
) UserData {
	word := ""
	switch difficulty {
	case 1:
		word = hgd.GetRandomWord(WordListEasy)
	case 2:
		word = hgd.GetRandomWord(WordListMedium)
	case 3:
		word = hgd.GetRandomWord(WordListHard)
	default:
		word = hgd.GetRandomWord(WordListMedium)
	}
	invword, alreadyguested := CreateInvisibleWord(word)
	return CreateUserData(
		wins,
		loses,
		word,
		invword,
		alreadyguested,
		10,
		difficulty,
		false,
	)
}

func UserDataToDict(data UserData) map[string]interface{} {
	return map[string]interface{}{
		"wins":            data.Wins,
		"loses":           data.Loses,
		"last_connection": data.LastConnection,
		"word":            data.Word,
		"word_hidden":     data.WordHidden,
		"guessed_letters": data.GuessedLetters,
		"health":          data.Health,
		"difficulty":      data.Difficulty,
		"is_over":         data.IsOver,
	}
}

func DictToUserData(data map[string]interface{}) UserData {
	return UserData{
		Wins:           int(data["wins"].(float64)),
		Loses:          int(data["loses"].(float64)),
		LastConnection: data["last_connection"].(string),
		Word:           data["word"].(string),
		WordHidden:     data["word_hidden"].(string),
		GuessedLetters: data["guessed_letters"].(string),
		Health:         int(data["health"].(float64)),
		Difficulty:     int(data["difficulty"].(float64)),
		IsOver:         data["is_over"].(bool),
	}
}

func UserDataToFile(data UserData) (string, error) {
	dict := UserDataToDict(data)
	fmt.Println(dict)
	jsondata, err := json.Marshal(dict)
	if err != nil {
		return "", err
	}
	encrypted_data, err2 := Encrypt(Key, string(jsondata))
	if err2 != nil {
		return "", err2
	}
	filedir := "temp/uploads/user_data_" + time.Now().Format("20060102150405") + ".txt"
	err3 := os.WriteFile(filedir, []byte(encrypted_data), 0777)
	if err3 != nil {
		return "", err3
	}
	fmt.Printf("User data saved to %s\n", filedir)
	return filedir, nil

}

func UserDataFromFile(fileDir string) (UserData, error) {
	file, err := os.ReadFile(fileDir)
	if err != nil {
		return UserData{}, err
	}
	decrypted_data, err2 := Decrypt(Key, string(file))
	if err2 != nil {
		return UserData{}, err2
	}
	var raw_data map[string]interface{}
	err3 := json.Unmarshal([]byte(decrypted_data), &raw_data)
	if err3 != nil {
		return UserData{}, err3
	}
	return DictToUserData(raw_data), nil
}
