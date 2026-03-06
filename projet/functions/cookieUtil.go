package functions

import (
	"encoding/json"
	"net/http"
)

// Fonction qui sauvegarde un cookie
func SaveNewCookie(w http.ResponseWriter, gamedata UserData) {
	// Convertion de la structure en string json
	raw_data := UserDataToDict(gamedata)
	stringified_data, err := json.Marshal(raw_data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Encrytage de la string
	encrypted_data, err := Encrypt(Key, string(stringified_data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Création du cookie
	cookie := CreateCookie(encrypted_data)
	// Sauvegarde du cookie
	http.SetCookie(w, cookie)
}

func CreateCookie(gamedata_stringified string) *http.Cookie {
	cookie := http.Cookie{
		Name:     "hangmanWeb-Save",
		Value:    gamedata_stringified,
		Path:     "/",
		MaxAge:   0,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	return &cookie
}

func GetCookie(r *http.Request) *http.Cookie {
	cookie, err := r.Cookie("hangmanWeb-Save")
	if err != nil {
		return nil
	}
	return cookie
}

func GetCookieData(cookie *http.Cookie) UserData {
	var raw_data map[string]interface{}
	// Décryptage du string
	decrypted_data, err := Decrypt(Key, cookie.Value)
	if err != nil {
		return UserData{}
	}
	json.Unmarshal([]byte(decrypted_data), &raw_data)
	return CreateUserData(
		int(raw_data["wins"].(float64)),
		int(raw_data["loses"].(float64)),
		raw_data["word"].(string),
		raw_data["word_hidden"].(string),
		raw_data["guessed_letters"].(string),
		int(raw_data["health"].(float64)),
		int(raw_data["difficulty"].(float64)),
		raw_data["is_over"].(bool),
	)
}
