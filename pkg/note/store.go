package note

import (
	"encoding/json"
	"io/ioutil"
	"os"
)

const storeFile = "notes.json"

func SaveNotes(notes []Note) error {
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(storeFile, data, 0644)
}

func LoadNotes() ([]Note, error) {
	if _, err := os.Stat(storeFile); os.IsNotExist(err) {
		return []Note{}, nil
	}

	data, err := ioutil.ReadFile(storeFile)
	if err != nil {
		return nil, err
	}

	var notes []Note
	err = json.Unmarshal(data, &notes)
	if err != nil {
		return nil, err
	}
	return notes, nil
}
