package main

import (
	"fmt"
	"os"
	"scramble-organizer/organizer"
)

func main() {
	o := organizer.NewOrganizer()

	if err := o.OrganizScramble(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
