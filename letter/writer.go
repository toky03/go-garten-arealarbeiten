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

func WriteLetter(member model.Member, content model.Translations) error {

	letter := docx.New().UseTemplate("default", DefaultTemplateFilesList, os.DirFS(".")).WithA4Page()

	sender := letter.AddParagraph()

	r, err := sender.AddInlineDrawingFrom("data/logo.png")

	if err != nil {
		panic(err)
	}
	r.Children[0].(*docx.Drawing).Inline.Size(r.Children[0].(*docx.Drawing).Inline.Extent.CX*3/5, r.Children[0].(*docx.Drawing).Inline.Extent.CY*3/5)

	// set Name and parzelle on same paragraph as image
	sender.AddTab()
	sender.AddText("Parzelle " + member.Parzelle)

	nameHeader := letter.AddParagraph()
	nameHeader.AddTab().AddTab()
	nameHeader.AddText(member.Name)

	adresseHeader := letter.AddParagraph()
	adresseHeader.AddTab().AddTab()
	adresseHeader.AddText(member.Adresse)

	ortHeader := letter.AddParagraph()
	ortHeader.AddTab().AddTab()
	ortHeader.AddText(member.Ort)

	letter.AddParagraph()
	letter.AddParagraph()
	letter.AddParagraph()
	letter.AddParagraph()

	date := letter.AddParagraph()

	date.AddTab().AddTab()

	now := time.Now()

	dateFormatted := fmt.Sprintf("%s, %02d.%02d.%04d", "Brügg", now.Day(), now.Month(), now.Year())

	date.AddText(dateFormatted)

	letter.AddParagraph()

	title := letter.AddParagraph()

	title.AddText(content.Aufgebot).Bold().Underline("single").Font("Arial Bold", "", "cs").Size("48")

	welcome := letter.AddParagraph()

	welcome.AddText(content.Title).Bold().Font("Arial Bold", "", "cs").Size("36")

	am := letter.AddParagraph()

	am.AddText(content.DateInit).Font("Arial Bold", "", "cs").Size("36").AddTab()
	am.AddText(content.Date).Size("36").Underline("single").Font("Arial Bold", "", "cs")

	um := letter.AddParagraph()

	um.AddText(content.TimeInit).Size("36").Font("Arial Bold", "", "cs").AddTab()
	um.AddText(content.Time).Size("36").Underline("single").Font("Arial Bold", "", "cs")

	wo := letter.AddParagraph()

	wo.AddText(content.WhereInit).Font("Arial Bold", "", "cs").Size("36").AddTab()
	wo.AddText(content.Where).Size("36").Underline("single").Font("Arial Bold", "", "cs")
	letter.AddParagraph()

	german := letter.AddParagraph()
	german.AddText(content.Excuses).Font("Arial Bold", "", "cs")

	letter.AddParagraph()

	letter.AddParagraph()
	letter.AddParagraph()

	letter.AddParagraph()

	regards := letter.AddParagraph()

	regards.AddTab().AddTab()

	regards.AddText(content.Comitee)

	//reason := strings.Join(content.Gruende, "_")

	letterName := fmt.Sprintf("%03s_%s", member.Parzelle, strings.ReplaceAll(strings.ReplaceAll(member.Name, " ", "_"), "/", ""))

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
