package main

import (
	"addressbook/model"
	"addressbook/service"
	"fmt"
	"log"
	"os"
	"strconv"
)

func usage() {
	fmt.Println("Usage:")
	fmt.Println("  addressbook add <id> <name> <phone>")
	fmt.Println("  addressbook list")
	fmt.Println("  addressbook delete <id>")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "add":
		if len(os.Args) < 5 {
			usage()
			log.Fatal("add requires id name phone")
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatalf("invalid id: %v", err)
		}
		name := os.Args[3]
		phone := os.Args[4]
		c := model.Contact{ID: id, Name: name, Phone: phone}
		if err := service.AddContact(c); err != nil {
			log.Fatalf("failed to add contact: %v", err)
		}
		fmt.Println("contact added")

	case "list":
		contacts, err := service.ListContacts()
		if err != nil {
			log.Fatalf("failed to list contacts: %v", err)
		}
		for _, c := range contacts {
			fmt.Printf("ID: %d Name: %s Phone: %s\n", c.ID, c.Name, c.Phone)
		}

	case "delete":
		if len(os.Args) < 3 {
			usage()
			log.Fatal("delete requires id")
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatalf("invalid id: %v", err)
		}
		if err := service.DeleteContact(id); err != nil {
			log.Fatalf("failed to delete contact: %v", err)
		}
		fmt.Println("contact deleted")

	default:
		usage()
		os.Exit(1)
	}
}
