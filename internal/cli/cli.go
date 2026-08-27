package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"exelpa-v2/internal/models"
)

type CLI struct {
	scanner *bufio.Scanner
	owners  []models.Owner
}

func New() *CLI {
	return &CLI{
		scanner: bufio.NewScanner(os.Stdin),
		owners:  make([]models.Owner, 0),
	}
}

func (c *CLI) Run() {
	for {
		fmt.Println("=== Main Menu ===")
		fmt.Println("1. Add Owner")
		fmt.Println("2. Add Account")
		fmt.Println("0. Exit")
		switch c.prompt("> ") {
		case "1":
			c.addOwnerFlow()
		case "2":
			c.addAccountFlow()
		case "0":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}

func (c *CLI) prompt(label string) string {
	fmt.Print(label)
	if !c.scanner.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(c.scanner.Text())
}

func (c *CLI) addOwnerFlow() (models.Owner, bool) {
	fmt.Println("=== Add Owner ===")
	fmt.Println("(press Enter on empty FirstName to go back, enter \"0\" to exit)")
	firstName := c.prompt("FirstName: ")
	if firstName == "" {
		return models.Owner{}, false
	}
	if firstName == "0" {
		os.Exit(0)
	}
	lastName := c.prompt("LastName: ")
	middleName := c.prompt("MiddleName (optional): ")
	var middleNamePtr *string
	if middleName != "" {
		middleNamePtr = &middleName
	}
	owner := models.Owner{
		FirstName:  firstName,
		LastName:   lastName,
		MiddleName: middleNamePtr,
	}

	fmt.Printf("You entered: %s\n", formatOwner(owner))
	switch strings.ToLower(c.prompt("Save this owner? (y/n): ")) {
	case "y", "yes":
		c.owners = append(c.owners, owner)
		fmt.Println("Owner stored.")
		return owner, true
	default:
		fmt.Println("Owner discarded.")
		return owner, false
	}
}

func (c *CLI) addAccountFlow() {
	var selected models.Owner
	for {
		fmt.Println("=== Add Account ===")
		fmt.Println("1. Choose existing owner")
		fmt.Println("2. Create new owner")
		fmt.Println("3. Back")
		fmt.Println("0. Exit")
		switch c.prompt("> ") {
		case "1":
			if len(c.owners) == 0 {
				fmt.Println("No owners yet. Create a new owner first.")
				continue
			}
			idx, ok := c.pickOwner()
			if !ok {
				continue
			}
			selected = c.owners[idx]
		case "2":
			created, ok := c.addOwnerFlow()
			if !ok {
				continue
			}
			selected = created
		case "3":
			return
		case "0":
			fmt.Println("Exiting...")
			os.Exit(0)
		default:
			fmt.Println("Unknown option, try again.")
			continue
		}

		c.enterAccountNumber(selected)
	}
}

func (c *CLI) pickOwner() (int, bool) {
	fmt.Println("Choose an owner:")
	for i, owner := range c.owners {
		fmt.Printf("%d. %s\n", i+1, formatOwner(owner))
	}
	back := len(c.owners) + 1
	fmt.Printf("%d. Back\n", back)
	pick := c.prompt("> ")
	if pick == strconv.Itoa(back) {
		return 0, false
	}
	idx, err := strconv.Atoi(pick)
	if err != nil || idx < 1 || idx > len(c.owners) {
		fmt.Println("Invalid selection.")
		return 0, false
	}
	return idx - 1, true
}

func (c *CLI) enterAccountNumber(owner models.Owner) {
	fmt.Println("=== Add Account ===")
	fmt.Printf("Owner: %s\n", formatOwner(owner))
	fmt.Println("(account number \"0\" to exit, empty to go back)")
	number := c.prompt("Account number: ")
	if number == "0" {
		os.Exit(0)
	}
	if number == "" {
		return
	}
	fmt.Printf("Account number entered: %s\n", number)
}

func formatOwner(o models.Owner) string {
	name := o.FirstName + " " + o.LastName
	if o.MiddleName != nil {
		name += " " + *o.MiddleName
	}
	return strings.TrimSpace(name)
}