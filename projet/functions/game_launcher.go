package functions

import (
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strconv"

	hgd "github.com/CookieG77/hangman/functions"
)

// Fonction qui lance le jeu et fais la gestion des arguments
func LaunchGame() {
	// Nettoie le terminal pour une meilleure visibilité au lancement du serveur
	hgd.ClearCmd()

	// Simple code pour nettoyer le dossier temp et nettoyer le terminal si le serveur est arrêté
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		for sig := range c {
			if sig == os.Interrupt {
				os.RemoveAll("temp/")
				hgd.ClearCmd()
				os.Exit(1)
			}
		}
	}()

	// Nettoyage et création des dossiers temporaires
	os.RemoveAll("temp/")
	os.Mkdir("temp", os.ModePerm)
	os.Mkdir("temp/uploads", os.ModePerm)
	os.Mkdir("temp/downloads", os.ModePerm)

	// Gestion des arguments
	Args := hgd.GetArgs()
	if slices.Contains(Args, "--port") {
		// Gestion argument '--port [port]'
		if len(Args) > slices.Index(Args, "--port")+1 {
			rawProposedPort := Args[slices.Index(Args, "--port")+1]
			proposedPort, err := strconv.Atoi(rawProposedPort)

			if err != nil || proposedPort < 1 || proposedPort > 65535 {
				fmt.Println("Le port proposé n'est pas un nombre valide.")
				os.Exit(1)
			}
			Port = rawProposedPort
		}
	}

	// Lancement du serveur local
	LaunchLocalServer()
}
