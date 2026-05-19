package config

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
	"toky.ch/model"
)

func ReadTranslations() (map[string]model.Translations, error) {
	excel, err := excelize.OpenFile(configurationWorkbookPath)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = excel.Close()
	}()

	translations := make(map[string]model.Translations, 0)

	de, err := readTranslated(excel, "de")
	if err != nil {
		return nil, err
	}
	translations["de"] = de

	fr, err := readTranslated(excel, "fr")
	if err != nil {
		return nil, err
	}

	translations["fr"] = fr
	return translations, nil

}

func readTranslated(excel *excelize.File, language string) (t model.Translations, e error) {
	rows, err := excel.GetRows(language)
	if err != nil {
		return model.Translations{}, fmt.Errorf("worksheet %q konnte nicht gelesen werden: %w", language, err)
	}

	if len(rows) == 0 {
		return model.Translations{}, fmt.Errorf("worksheet %q ist leer", language)
	}

	headerIndex := mapHeaders(rows[0])
	values := make(map[string]string)

	for i, row := range rows {
		if i == 0 {
			continue
		}

		key := valueAt(row, headerIndex, "key", 0)
		if key == "" {
			continue
		}

		value := valueAt(row, headerIndex, "value", 1)
		values[strings.ToLower(key)] = value
	}

	missing := make([]string, 0)
	required := []string{
		"aufgebot",
		"title",
		"date_init",
		"date",
		"time_init",
		"time",
		"where_init",
		"where",
		"excuses",
		"comitee",
	}
	for _, key := range required {
		if _, ok := values[key]; !ok {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		return model.Translations{}, fmt.Errorf(
			"worksheet %q fehlt Konfigurationen: %s",
			language,
			strings.Join(missing, ", "),
		)
	}

	return model.Translations{
		Aufgebot:  values["aufgebot"],
		Title:     values["title"],
		DateInit:  values["date_init"],
		Date:      values["date"],
		TimeInit:  values["time_init"],
		Time:      values["time"],
		WhereInit: values["where_init"],
		Where:     values["where"],
		Excuses:   values["excuses"],
		Comitee:   values["comitee"],
	}, nil
}
