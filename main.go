package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/DSAD4332/assignment1/bank"
	"github.com/DSAD4332/assignment1/company"
	"github.com/DSAD4332/assignment1/library"
	"github.com/DSAD4332/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1.Library  2.Shapes  3.Company  4.Bank")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.RunMenu(scanner)
		default:
			fmt.Println("Unknown option.")
		}
	}
}
