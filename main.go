package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Nodir270/assignment1/bank"
	"github.com/Nodir270/assignment1/company"
	"github.com/Nodir270/assignment1/library"
	"github.com/Nodir270/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== AP1 Assignment 1 – Go Basics ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.PrintShapes()
		case "3":
			company.RunMenu(scanner)
		case "4":
			bank.RunMenu(scanner)
		case "0":
			fmt.Println("Goodbye.")
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}
