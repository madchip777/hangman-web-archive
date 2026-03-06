package functions

import (
	"math/rand"
	"strings"
)

// Fonction qui crée un mot caché, car non celle du Hangman.go original ne respetais pas les consignes
func CreateInvisibleWord(word string) (string, string) {
	// ================= Revelation des lettres ================
	reveledword := ConvertWordToInvisible(word, GetRandomLetters(word))
	// ================= Lettres déjà utilisées ================
	unusableletters := SetUnusableLetters(reveledword)
	return reveledword, unusableletters // le word en __ et le string de qui est deja utilisé stp
}

// Transforme un mot en "_", sauf les lettres à garder
func ConvertWordToInvisible(fullword string, letterstokeep string) string {
	// ===================Conversion du mot en "_" ===================
	convertedWord := ""
	for _, char := range fullword {
		if strings.Contains(letterstokeep, string(char)) {
			convertedWord += string(char)
		} else {
			if char == ' ' {
				convertedWord += " "
			} else {
				convertedWord += "_"
			}
		}
	}
	return convertedWord
}

// Fonction qui révèle des lettres aléatoirement, renvois lettre deja utilisé/ evité duplicata utilisateurs
func GetRandomLetters(fullword string) string {
	//====================================Initialisation des variables ===================
	willberemplaced := ""
	totalLetters := len(fullword)
	lettersToReveal := totalLetters / 2
	revealedCount := 0
	motRunes := []rune(fullword) // Convert the word to a slice of runes for proper indexing

	// ======================================= Boucle pour révéler les lettres =================================

	for revealedCount < lettersToReveal {
		// Pick a random index
		randomIndex := rand.Intn(totalLetters)
		letter := motRunes[randomIndex]
		// If the letter is already revealed, skip it
		if strings.Contains(willberemplaced, string(letter)) {
			continue
		}
		//  ==================Reveal the letter and count its occurrences ================
		willberemplaced += string(letter)
		occurrences := 0
		for _, char := range motRunes {
			if char == letter {
				occurrences++
			}
		}
		//  ===================Update the revealed count and ensure we don't exceed the target ================
		revealedCount += occurrences
		if revealedCount > lettersToReveal {
			revealedCount = lettersToReveal // Prevent overshooting
		}
	}
	// ===================Replace the unrevealed letters with "_" ===================
	willberemplaced = ConvertWordToInvisible(willberemplaced, fullword)

	return willberemplaced
}

// Recup le mot revellé et renvois les lettres deja revellé sauf " " et "_"
func SetUnusableLetters(unrevealedword string) string {
	stringy := ""
	for _, char := range unrevealedword {
		if char != ' ' && char != '_' {
			stringy += string(char)
		}
	}
	return stringy
}
