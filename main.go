package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/DSAD4332/assignment1/library"
	"github.com/DSAD4332/assignment1/shapes"
	"github.com/DSAD4332/assignment1/company"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1.Library  2.Shapes  3.Company")
		fmt.Print("> ")

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		default:
			fmt.Println("Unknown option.")
		}
	}
}
