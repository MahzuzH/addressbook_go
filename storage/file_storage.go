package storage

import (
	"addressbook/model"
	"encoding/json"
	"os"
	"path/filepath"
)

const contactsFile = "data/contact.json"

func GetContacts() ([]model.Contact, error) {
	data, err := os.ReadFile(contactsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Contact{}, nil
		}
		return nil, err
	}

	var contacts []model.Contact
	err = json.Unmarshal(data, &contacts)
	if err != nil {
		return nil, err
	}

	return contacts, nil
}

func SaveContact(c model.Contact) error {
	contacts, err := GetContacts()
	if err != nil {
		return err
	}

	contacts = append(contacts, c)
	return SaveAllContacts(contacts)
}

func SaveAllContacts(contacts []model.Contact) error {
	// ensure directory exists
	if err := os.MkdirAll(filepath.Dir(contactsFile), 0755); err != nil {
		return err
	}

	newData, err := json.MarshalIndent(contacts, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(contactsFile, newData, 0644)
}
