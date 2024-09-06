package config

import (
	"encoding/csv"
	"log"
	"os"

	"gopkg.in/yaml.v3"
	"toky.ch/model"
)

func ReadRenter() ([]model.Renter, error) {

	file, err := os.Open("data/renter.csv")

	if err != nil {
		return []model.Renter{}, err
	}

	defer file.Close()

	csvReader := csv.NewReader(file)

	records, err := csvReader.ReadAll()

	if err != nil {
		log.Fatalf(err.Error())
		return []model.Renter{}, err
	}

	renter := make([]model.Renter, 0)

	for i, record := range records {

		// skip first row as it is header row
		if i == 0 {
			continue
		}
		var lastReason string
		var lastReminder string

		kuendigung := false

		if len(record) >= 7 {
			kuendigung = record[6] == "1"
		}

		if len(record) >= 8 {
			lastReason = record[7]
		}

		if len(record) >= 9 {
			lastReminder = record[8]
		}
		renter = append(renter, model.Renter{
			Parzelle:      record[0],
			Unkraut:       record[1] == "1",
			Unordnung:     record[2] == "1",
			Anpflanzen:    record[3] == "1",
			Strauch:       record[4] == "1",
			Weg:           record[5] == "1",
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
