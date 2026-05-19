package config

import (
	"fmt"

	"github.com/xuri/excelize/v2"
	"toky.ch/model"
)

func ReadMembers() (map[string]model.Member, error) {
	excel, err := excelize.OpenFile("data/Mitgliederliste Aktuell.xlsx")

	members := make(map[string]model.Member, 0)

	defer func() {
		if err := excel.Close(); err != nil {
			return
		}
	}()

	if err != nil {
		return members, err
	}

	rows, err := excel.GetRows("Mitgliederliste")

	if err != nil {
		return members, err
	}

	for i, row := range rows {
		// skip first row as this is the header Row
		if i == 0 {
			continue

		}

		if len(row) < 11 {
			continue
		}

		zip := row[4]
		lang := row[11]
		if zip == "" || lang == "" {
			continue
		}

		lastName := row[1]
		firstName := row[2]
		address := row[3]
		city := row[5]

		parzelle := row[0]

		var gender string

		if len(row) >= 16 {
			gender = row[15]
		}

		members[parzelle] = model.Member{
			Parzelle:       parzelle,
			Name:           fmt.Sprintf("%s %s", firstName, lastName),
			MemberLastName: lastName,
			Adresse:        address,
			Ort:            fmt.Sprintf("%s %s", zip, city),
			Language:       lang,
			Gender:         gender,
		}
	}

	return members, nil

}
