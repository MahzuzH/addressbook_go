package service

import (
	"addressbook/model"
	file_storage "addressbook/storage"
)

func AddContact(c model.Contact) error {
	// Implementation to add contact to the address book
	return file_storage.SaveContact(c)
}

func ListContacts() ([]model.Contact, error) {
	// Implementation to list all contacts from the address book
	return file_storage.GetContacts()
}

func DeleteContact(id int) error {
	// Implementation to delete a contact by ID from the address book
	contacts, err := file_storage.GetContacts()
	if err != nil {
		return err
	}
	var updatedContacts []model.Contact
	for _, contact := range contacts {
		if contact.ID != id {
			updatedContacts = append(updatedContacts, contact)
		}
	}
	return file_storage.SaveAllContacts(updatedContacts)
}
