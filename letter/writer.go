package letter

import (
	"embed"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/fumiama/go-docx"
	"toky.ch/model"
)

var (
	TemplateXMLFS embed.FS

	// DefaultTemplateFilesList is the files list under TemplateXMLFS/xml/default
	DefaultTemplateFilesList = []string{
		"_rels/.rels",
		"docProps/app.xml",
		"docProps/core.xml",
		"word/theme/theme1.xml",
		"word/fontTable.xml",
		"word/styles.xml",
		"[Content_Types].xml",
	}
)

func WriteLetter(member model.Member, content model.TranslatedDocumentContent) error {

	letter := docx.New().UseTemplate("default", DefaultTemplateFilesList, os.DirFS(".")).WithA4Page()

	sender := letter.AddParagraph()

	r, err := sender.AddInlineDrawingFrom("data/logo.png")

	if err != nil {
		panic(err)
	}
	r.Children[0].(*docx.Drawing).Inline.Size(r.Children[0].(*docx.Drawing).Inline.Extent.CX*2/5, r.Children[0].(*docx.Drawing).Inline.Extent.CY*2/5)

	// set Name and parzelle on same paragraph as image
	sender.AddTab()
	sender.AddText(content.Parzelle + " " + member.Parzelle)

	nameHeader := letter.AddParagraph()
	nameHeader.AddTab()
	nameHeader.AddText(member.Name)

	adresseHeader := letter.AddParagraph()
	adresseHeader.AddTab()
	adresseHeader.AddText(member.Adresse)

	ortHeader := letter.AddParagraph()
	ortHeader.AddTab()
	ortHeader.AddText(member.Ort)

	letter.AddParagraph()
	letter.AddParagraph()
	letter.AddParagraph()
	letter.AddParagraph()

	date := letter.AddParagraph()

	date.AddTab()

	now := time.Now()

	dateFormatted := fmt.Sprintf("%s, %02d.%02d.%04d", content.SenderCity, now.Day(), now.Month(), now.Year())

	date.AddText(dateFormatted)

	letter.AddParagraph()

	title := letter.AddParagraph()

	title.AddText(fmt.Sprintf("%s / %s %s", content.Title, content.Parzelle, member.Parzelle)).Bold()

	welcome := letter.AddParagraph()

	welcome.AddText(fmt.Sprintf("%s %s", content.Greetings, content.Anschrift))

	firstParagraph := letter.AddParagraph()

	firstParagraph.AddText(content.Paragraph)

	if content.SecondParagraph != "" {
		secondParagraph := letter.AddParagraph()

		secondParagraph.AddText(content.SecondParagraph)
	}

	bestWishes := letter.AddParagraph()

	bestWishes.AddText(content.Wishes)

	regards := letter.AddParagraph()

	regards.AddText(content.InNameOf)

	letter.AddParagraph()
	letter.AddParagraph()

	letter.AddParagraph()

	senderName := letter.AddParagraph()
	senderName.AddText(content.Sender)
	senderFunction := letter.AddParagraph()
	senderFunction.AddText(content.SenderFunction)

	reason := strings.Join(content.Gruende, "_")

	letterName := fmt.Sprintf("%03s_%s_%s", member.Parzelle, strings.ReplaceAll(strings.ReplaceAll(member.Name, " ", "_"), "/", ""), reason)

	file, err := os.Create(fmt.Sprintf("output/%s.docx", letterName))

	if err != nil {
		return err
	}

	_, err = letter.WriteTo(file)

	if err != nil {
		log.Printf("could not write file %s", err)
		return err
	}

	err = file.Close()
	if err != nil {
		return err
	}
	return nil

}
