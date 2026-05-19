package main

import (
	"log"
	"os"

	"toky.ch/config"
	"toky.ch/letter"
	"toky.ch/model"
)

func main() {

	logfile, err := os.Create("logfile.txt")
	if err != nil {
		log.Panicf("Logfile konnte nicht erstellt werden")
	}
	defer logfile.Close()

	log.SetOutput(logfile)

	renter, err := config.ReadRenter()
	if err != nil {
		log.Panicf("Laufliste kann nicht gelesen werden")
	}

	members, err := config.ReadMembers()

	if err != nil {
		log.Panicf("Migliederliste konnte nicht gelesen werden")
	}

	//properties, err := config.ReadProperties()

	if err != nil {
		log.Panicf("Konfigurationen konnten nicht gelesen werden")
	}

	translations, err := config.ReadTranslations()

	if err != nil {
		log.Panicf("Übersetzungen konnten nicht gelesen werden")
	}

	for _, ren := range renter {
		member, ok := members[ren.Parzelle]
		if !ok {
			log.Printf("Parzelle %s konnte nicht in der Mitgliederliste gefunden werden", ren.Parzelle)
			continue
		}

		//contentTranslated := letter.CreateContent(ren, member, translations, properties)

		var translatedContent model.Translations
		if member.Language == "D" {
			translatedContent = translations["de"]
		} else {
			translatedContent = translations["fr"]
		}
		letter.WriteLetter(member, translatedContent)

	}

}
