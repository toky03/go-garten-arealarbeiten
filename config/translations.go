package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
	"toky.ch/model"
)

func ReadTranslations() (map[string]model.Translations, error) {

	translations := make(map[string]model.Translations, 0)

	de, err := readTranslated("de")
	if err != nil {
		return nil, err
	}
	translations["de"] = de

	fr, err := readTranslated("fr")
	if err != nil {
		return nil, err
	}

	translations["fr"] = fr
	return translations, nil

}

func readTranslated(language string) (t model.Translations, e error) {
	yamlFile, err := os.ReadFile(fmt.Sprintf("data/%s.yaml", language))
	if err != nil {
		return model.Translations{}, err
	}

	err = yaml.Unmarshal(yamlFile, &t)

	if err != nil {
		return model.Translations{}, err
	}
	return
}
