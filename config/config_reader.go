package config

import (
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
	"gopkg.in/yaml.v3"
	"toky.ch/model"
)

func ReadRenter() ([]model.Renter, error) {
	excel, err := excelize.OpenFile(configurationWorkbookPath)
	if err != nil {
		return []model.Renter{}, err
	}

	defer func() {
		_ = excel.Close()
	}()

	records, err := excel.GetRows("renter")
	if err != nil {
		return []model.Renter{}, err
	}

	headerIndex := map[string]int{}
	if len(records) > 0 {
		headerIndex = mapHeaders(records[0])
	}

	renter := make([]model.Renter, 0)

	for i, record := range records {
		// skip first row as it is header row
		if i == 0 {
			continue
		}

		parzelle := valueAt(record, headerIndex, "parzelle", 0)
		if strings.TrimSpace(parzelle) == "" {
			continue
		}

		kuendigung := parseSpreadsheetBool(valueAt(record, headerIndex, "kuendigung", 6))
		lastReason := valueAt(record, headerIndex, "letzter_grund", 7)
		lastReminder := valueAt(record, headerIndex, "letzte_mahnung", 8)

		renter = append(renter, model.Renter{
			Parzelle:      parzelle,
			Kuendigung:    kuendigung,
			LetzterGrund:  lastReason,
			LetzteMahnung: lastReminder,
		})
	}

	return renter, nil

}

func ReadProperties() (p model.Properties, e error) {

	yamlFile, err := os.ReadFile("data/config.yaml")
	if err != nil {
		return model.Properties{}, err
	}

	err = yaml.Unmarshal(yamlFile, &p)

	if err != nil {
		return model.Properties{}, err
	}
	return

}
