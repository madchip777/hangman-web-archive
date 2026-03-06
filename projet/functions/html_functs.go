package functions

import (
	"html/template"
	"io"
	"net/http"
	"os"
	"time"

	hgd "github.com/CookieG77/hangman/functions"
)

// Variables globals

var WordListEasy []string = hgd.ReadWordFile("data/word_easy.txt")
var WordListMedium []string = hgd.ReadWordFile("data/word_medium.txt")
var WordListHard []string = hgd.ReadWordFile("data/word_hard.txt")
var Key string = "1234567890123456" // Clé de cryptage pour les cookies (16 bytes)
var Port string

// Fonction à utiliser pour les pages qui ne néccessite pas de traitement particulier
func MakeTemplateAndExecute(w http.ResponseWriter, r *http.Request, templateDir string, pageDir string, content interface{}) {
	tmpl := MakeTemplate(w, r, templateDir, pageDir)
	ExecuteTemplate(w, tmpl, content)
}

// Fonction qui crée un template
func MakeTemplate(w http.ResponseWriter, r *http.Request, templateDir string, pageDir string) *template.Template {
	tmpl, err := template.New("base.html").ParseFiles(templateDir, pageDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return nil
	}
	return tmpl
}

// Fonction qui exécute un template donner
func ExecuteTemplate(w http.ResponseWriter, tmpl *template.Template, content interface{}) {
	if err := tmpl.Execute(w, content); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Handler pour les pages d'erreurs.
func PageErrorHandler(w http.ResponseWriter, r *http.Request, status int, supposedPath string) bool {
	if r.URL.Path != supposedPath {
		w.WriteHeader(status)
		switch status {
		case http.StatusNotFound:
			Page404(w, r)
		default:
			UnhanddledErrorPage(w, r, status)
		}
		return true // Il y a eu une erreur
	}
	return false // Il y a pas eu d'erreur (en tout cas une que je gère)
}

// Handler pour les téléchargements (ici, il est adapté pour les sauvegarde).
func DownloadHandler(w http.ResponseWriter, r *http.Request, path string, fileDir string) {
	// Définir les en-têtes HTTP
	filename := "HW-Sauvegarde-du-" + time.Now().Format("20060102150405") + ".txt"
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.Header().Set("Content-Type", "text/plain")

	// Ouverture du fichier
	file, err := os.Open(fileDir)
	if err != nil {
		http.Error(w, "Erreur durant l'ouverture du fichier", http.StatusInternalServerError)
		return
	}

	// Envoyer le fichier au client
	_, err = io.Copy(w, file)
	if err != nil {
		http.Error(w, "Erreur durant l'envoi du fichier", http.StatusInternalServerError)
		return
	}
}

// Lance le serveur local pour le jeu
func LaunchLocalServer() {
	// Charge les fichiers css
	http.Handle("/css/", http.StripPrefix("/css", http.FileServer(http.Dir("./static"))))
	// Charge les images en png
	http.Handle("/img/", http.StripPrefix("/img", http.FileServer(http.Dir("./static/imgs"))))

	// Définit les routes du serveur
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { HomePage(w, r, "/") })
	http.HandleFunc("/select-gamemode", func(w http.ResponseWriter, r *http.Request) { SelectGameMod(w, r, "/select-gamemode") })
	http.HandleFunc("/game", func(w http.ResponseWriter, r *http.Request) { GamePage(w, r, "/game") })
	http.HandleFunc("/game/win", func(w http.ResponseWriter, r *http.Request) { WinOrLosePage(w, r, "/game/win", true) })
	http.HandleFunc("/game/lose", func(w http.ResponseWriter, r *http.Request) { WinOrLosePage(w, r, "/game/lose", false) })
	http.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) { SaveManager(w, r, "/save") })
	http.HandleFunc("/download/", func(w http.ResponseWriter, r *http.Request) { DownloadManager(w, r, "/download/") })

	// Définit le port du serveur local
	finalport := ""
	if Port != "" {
		finalport = ":" + Port
	} else {
		finalport = ":8080"
	}
	println("Serveur lancer sur : http://localhost" + finalport)

	// Lance le serveur local
	if err := http.ListenAndServe(finalport, nil); err != nil {
		panic(err)
	}
}
