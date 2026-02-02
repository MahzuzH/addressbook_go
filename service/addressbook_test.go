package service

import (
	"addressbook/model"
	"testing"
)

func TestAddContact(t *testing.T) {
	contact := model.Contact{
		ID:    1,
		Name:  "Test User",
		Phone: "8123456789",
	}

	err := AddContact(contact)
	if err != nil {
		t.Errorf("Failed to add contact: %v", err)
	}
}

func TestListContacts(t *testing.T) {
	contacts, err := ListContacts()
	if err != nil {
		t.Errorf("Failed to list contacts: %v", err)
	}

	if len(contacts) == 0 {
		t.Log("No contacts found")
	} else {
		t.Logf("Found %d contacts", len(contacts))
	}
}

func TestDeleteContact(t *testing.T) {
	// First add a contact
	contact := model.Contact{
		ID:    999,
		Name:  "Test Delete",
		Phone: "9876543210",
	}
	AddContact(contact)

	// Then delete it
	err := DeleteContact(999)
	if err != nil {
		t.Errorf("Failed to delete contact: %v", err)
	}

	// Verify it's deleted
	contacts, err := ListContacts()
	if err != nil {
		t.Errorf("Failed to list contacts after delete: %v", err)
	}

	for _, c := range contacts {
		if c.ID == 999 {
			t.Error("Contact was not deleted")
		}
	}
}
