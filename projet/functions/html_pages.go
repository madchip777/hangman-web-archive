package functions

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	hgd "github.com/CookieG77/hangman/functions"
)

// Page d'accueil
func HomePage(w http.ResponseWriter, r *http.Request, path string) {
	PageInfo := map[string]interface{}{
		"Title": "HDW - Home",
	}
	// Si erreur alors on arrête (logique quoi)
	if PageErrorHandler(w, r, http.StatusNotFound, path) {
		return
	}

	if cookie := GetCookie(r); cookie != nil {
		data := GetCookieData(cookie)
		PageInfo["Victories"] = data.Wins
		PageInfo["Loses"] = data.Loses
	} else {
		PageInfo["Victories"] = 0
		PageInfo["Loses"] = 0
	}
	MakeTemplateAndExecute(w, r, "templates/base.html", "templates/home.html", PageInfo)
}

// Page de sélection du mode de jeu
func SelectGameMod(w http.ResponseWriter, r *http.Request, path string) {
	PageInfo := map[string]interface{}{
		"Title":   "HDW - Select Game Mod",
		"PageDir": path,
	}
	if PageErrorHandler(w, r, http.StatusNotFound, path) {
		return
	}

	tmpl := MakeTemplate(w, r, "templates/base.html", "templates/select_game_mod.html")

	if cookie := GetCookie(r); cookie != nil {
		data := GetCookieData(cookie)
		if data.IsOver {
			PageInfo["IsOver"] = "true"
		} else {
			PageInfo["IsOver"] = "false"
		}
	} else {
		PageInfo["IsOver"] = "true"
	}

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		result := r.PostForm.Get("gametype")
		difficulty, err := strconv.Atoi(result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var data UserData

		if cookie := GetCookie(r); cookie != nil {
			oldData := GetCookieData(cookie)
			data = CreateNewUserData(oldData.Wins, oldData.Loses, difficulty)
		} else {
			data = CreateNewUserData(0, 0, difficulty)
		}

		SaveNewCookie(w, data)
		http.Redirect(w, r, "/game", http.StatusSeeOther)
	}

	ExecuteTemplate(w, tmpl, PageInfo)
}

// Page de jeu
func GamePage(w http.ResponseWriter, r *http.Request, path string) {
	PageInfo := map[string]interface{}{
		"Title":   "HDW - Playing",
		"PageDir": path,
	}
	if PageErrorHandler(w, r, http.StatusNotFound, path) {
		return
	}

	tmpl := MakeTemplate(w, r, "templates/base.html", "templates/game.html")

	// Si il n'y a pas de cookie alors on redirige vers la page de sélection du mode de jeu
	// Car il n'y a pas de données pour le jeu à proprement parler...

	var data UserData
	if cookie := GetCookie(r); cookie != nil {
		data = GetCookieData(cookie)
		if data.IsOver {
			http.Redirect(w, r, "/select-gamemode", http.StatusSeeOther)
		}
	} else {
		http.Redirect(w, r, "/select-gamemode", http.StatusSeeOther)
	}
	PageInfo["OldGuesses"] = data.GuessedLetters
	PageInfo["HiddenWord"] = data.WordHidden
	PageInfo["Lives"] = data.Health

	// On récupère le dessin du pendu
	PageInfo["PenduDrawing"] = GetPenduDrawing(data.Health)
	//debug
	// PageInfo["cacaprout"] = MakePenduDrawing(data.Health)

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		userGuess := r.PostForm.Get("guess")

		// Le joueur tente de deviner une lettre
		if len(userGuess) == 1 {
			newHidden := hgd.PlaceLetterInWord2(data.WordHidden, data.Word, userGuess)
			if !strings.Contains(data.GuessedLetters, userGuess) && !strings.Contains(data.WordHidden, userGuess) {
				if newHidden == data.WordHidden {
					data.Health--

					data.GuessedLetters += userGuess
				} else {
					data.WordHidden = newHidden
				}
			}
			// Le joueur tente de deviner le mot entier
		} else if len(userGuess) > 1 {
			if userGuess == data.Word {
				data.WordHidden = data.Word
			} else {
				data.Health -= 2
			}
		}

		// Gestion de la victoire/défaite
		if data.Health <= 0 {
			data.Loses++
			data.WordHidden = data.Word
			data.IsOver = true
			SaveNewCookie(w, data)
			http.Redirect(w, r, "/game/lose", http.StatusSeeOther)
		} else if data.WordHidden == data.Word {
			data.Wins++
			data.WordHidden = data.Word
			data.IsOver = true
			SaveNewCookie(w, data)
			http.Redirect(w, r, "/game/win", http.StatusSeeOther)
		}

		SaveNewCookie(w, data)
		http.Redirect(w, r, "/game", http.StatusSeeOther)
	}
	ExecuteTemplate(w, tmpl, PageInfo)
}

// Page de victoire/défaite
func WinOrLosePage(w http.ResponseWriter, r *http.Request, path string, hasWin bool) {
	PageInfo := map[string]interface{}{
		"Title":      "HDW - " + map[bool]string{true: "Victoire", false: "Défaite"}[hasWin],
		"GameResult": hasWin,
		"PageDir":    path,
	}
	if !hasWin {
		PageInfo["PenduDrawing"] = GetPenduDrawing(0)
	}
	if PageErrorHandler(w, r, http.StatusNotFound, path) {
		return
	}

	if cookie := GetCookie(r); cookie != nil {
		data := GetCookieData(cookie)
		PageInfo["Word"] = data.Word
		PageInfo["Wins"] = data.Wins
		PageInfo["Loses"] = data.Loses
	} else {
		http.Redirect(w, r, "/select-gamemode", http.StatusSeeOther)
	}

	MakeTemplateAndExecute(w, r, "templates/base.html", "templates/win_or_lose.html", PageInfo)
}

// Page de gestion de sauvegarde
func SaveManager(w http.ResponseWriter, r *http.Request, path string) {
	PageInfo := map[string]interface{}{
		"Title": "HDW - Gestionnaire de sauvegarde",
	}
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if PageErrorHandler(w, r, http.StatusNotFound, path) {
		return
	}

	tmpl := MakeTemplate(w, r, "templates/base.html", "templates/save_manager.html")

	var data UserData
	if cookie := GetCookie(r); cookie != nil {
		data = GetCookieData(cookie)
	} else {
		data = CreateNewUserData(0, 0, 1)
	}
	if r.Method == http.MethodPost {
		err := r.ParseMultipartForm(100 << 20)
		if err != nil {
			http.Error(w, "Erreur durant l'analyse du fichier", http.StatusBadRequest)
			return
		}
		formType := r.MultipartForm.Value["submit"]
		if len(formType) == 0 {
			http.Error(w, "Erreur durant la récupération du formulaire", http.StatusBadRequest)
			return
		}

		switch formType[0] {
		// Sauvegarde des données puis envoy du fichier au client
		case "save":
			fileDir, err := UserDataToFile(data)
			if err != nil {
				http.Error(w, "Erreur durant la sauvegarde des données", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/download/"+fileDir, http.StatusSeeOther)

			// Récupération du fichier fourni par l'utilisateur et traitement de celui-ci
		case "load":
			file, handler, err := r.FormFile("file")
			if err != nil {
				http.Error(w, "Erreur durant la récupération du fichier", http.StatusBadRequest)
				return
			}
			defer file.Close()

			fmt.Printf("Fichier reçu: %s (taille : %d octets, type : %s)\n", handler.Filename, handler.Size, handler.Header.Get("Content-Type"))

			// On commence par créer un fichier temporaire pour stocker le fichier reçu
			fileDir := "temp/downloads/user_data_" + time.Now().Format("20060102150405") + ".txt"
			tempFile, err := os.Create(fileDir)
			if err != nil {
				http.Error(w, "Erreur durant la création du fichier temporaire", http.StatusInternalServerError)
				return
			}
			defer tempFile.Close()

			// On copie le contenu du fichier reçu dans le fichier temporaire
			if _, err := io.Copy(tempFile, file); err != nil {
				http.Error(w, "Erreur durant la copie du fichier", http.StatusInternalServerError)
				return
			}

			// On lit le fichier temporaire pour récupérer les données
			importedData, err2 := UserDataFromFile(fileDir)
			if err2 != nil {
				http.Error(w, "Erreur durant la lecture du fichier", http.StatusInternalServerError)
				return
			}
			SaveNewCookie(w, importedData)
		}
	}

	ExecuteTemplate(w, tmpl, PageInfo)
}

// Page de téléchargement
func DownloadManager(w http.ResponseWriter, r *http.Request, path string) {
	// On récupère le chemin du fichier à télécharger
	fileDir := strings.TrimPrefix(r.URL.Path, path)

	// On vérifie que le fichier existe
	if _, err := os.Stat(fileDir); os.IsNotExist(err) {
		http.Error(w, "Fichier introuvable", http.StatusNotFound)
		return
	}

	// On envoie le fichier au client
	DownloadHandler(w, r, path, fileDir)
}

// Page d'erreur 404
func Page404(w http.ResponseWriter, r *http.Request) {
	PageInfo := map[string]interface{}{
		"Title": "HDW - Error 404",
	}
	MakeTemplateAndExecute(w, r, "templates/base.html", "templates/404.html", PageInfo)
}

// Page d'erreur non gérée
func UnhanddledErrorPage(w http.ResponseWriter, r *http.Request, status int) {
	PageInfo := map[string]interface{}{
		"Title":     "HDW - Error " + strconv.Itoa(status),
		"ErrorCode": status,
	}
	MakeTemplateAndExecute(w, r, "templates/base.html", "templates/error.html", PageInfo)
}
