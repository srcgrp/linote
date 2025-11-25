package category

import (
	"encoding/json"
	"io/ioutil"
	"os"
)

const storeFile = "categories.json"

func SaveCategories(categories []Category) error {
	data, err := json.MarshalIndent(categories, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(storeFile, data, 0644)
}

func LoadCategories() ([]Category, error) {
	if _, err := os.Stat(storeFile); os.IsNotExist(err) {
		return []Category{}, nil
	}

	data, err := ioutil.ReadFile(storeFile)
	if err != nil {
		return nil, err
	}

	var categories []Category
	err = json.Unmarshal(data, &categories)
	if err != nil {
		return nil, err
	}
	return categories, nil
}