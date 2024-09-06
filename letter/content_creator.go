package letter

import (
	"strings"

	"toky.ch/model"
)

func CreateContent(renter model.Renter, member model.Member, translations map[string]model.Translations, properties model.Properties) model.TranslatedDocumentContent {

	var translation model.Translations

	if member.Language == "F" {
		translation = translations["fr"]
	} else {
		translation = translations["de"]
	}

	var title string

	if renter.LetzteMahnung != "" {
		title = translation.TitleLetzteAufforderung
	} else if renter.Kuendigung {
		title = translation.TitleKuendigung
	} else {
		title = translation.TitleAufforderung
	}

	var anschrift string
	var anrede string
	if member.Gender == "m" {
		anrede = translation.AnredeSingular
		anschrift = translation.Herr + " " + member.MemberLastName
	} else if member.Gender == "f" {
		anrede = translation.AnredePlural
		anschrift = translation.Frau + " " + member.MemberLastName
	} else {
		anrede = translation.AnredePlural
		anschrift = translation.DamenUndHerren
	}

	var firstParagraph string

	gruende := make([]string, 0)

	if renter.Unkraut && renter.Unordnung {
		gruende = append(gruende, "unkraut")
		gruende = append(gruende, "unordnung")
		firstParagraph = replacePlaceholdersParagraph(translation.ParagraphUnkrautUnordnung, properties.DateRundgang, properties.DueDate)
	} else if renter.Unkraut && renter.Anpflanzen {
		gruende = append(gruende, "unkraut")
		gruende = append(gruende, "anpflanzen")
		firstParagraph = replacePlaceholdersParagraph(translation.ParagraphUnkrautAnpflanzen, properties.DateRundgang, properties.DueDate)
	} else if renter.Unkraut {
		gruende = append(gruende, "unkraut")
		firstParagraph = replacePlaceholdersParagraph(translation.ParagraphUnkraut, properties.DateRundgang, properties.DueDate)
	} else if renter.Anpflanzen {
		gruende = append(gruende, "anpflanzen")
		firstParagraph = replacePlaceholdersParagraph(translation.ParagraphAnpflanzen, properties.DateRundgang, properties.DueDate)
	} else if renter.Unordnung {
		gruende = append(gruende, "unordnung")
		firstParagraph = replacePlaceholdersParagraph(translation.ParagraphUnordnung, properties.DateRundgang, properties.DueDate)
	}

	var secondParagraph string

	if renter.LetzteMahnung != "" {
		secondParagraph = replacePlaceholdersSecondParagraph(translation.SecondParagraph, renter.LetzteMahnung, renter.LetzterGrund)
	}

	return model.TranslatedDocumentContent{
		Parzelle:        translation.Parzelle,
		SenderCity:      properties.SenderCity,
		Greetings:       anrede,
		Title:           title,
		Wishes:          translation.Wuensche,
		Gruende:         gruende,
		Anschrift:       anschrift,
		Paragraph:       firstParagraph,
		SecondParagraph: secondParagraph,
		InNameOf:        translation.Gruesse,
		Sender:          properties.SenderName,
		SenderFunction:  translation.SekretaerFunction,
	}
}

func replacePlaceholdersParagraph(inputParagraph, dateRundgang, dueDate string) string {
	replacedLastRundgang := strings.ReplaceAll(inputParagraph, "{dateRundgang}", dateRundgang)
	return strings.ReplaceAll(replacedLastRundgang, "{dueDate}", dueDate)
}

func replacePlaceholdersSecondParagraph(inputParagraph, lastRemindDate, lastReason string) string {
	replacedLastRundgang := strings.ReplaceAll(inputParagraph, "{lastRemindDate}", lastRemindDate)
	return strings.ReplaceAll(replacedLastRundgang, "{lastReason}", lastReason)
}
