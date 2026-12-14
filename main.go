package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/DSAD4332/assignment1/library"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")

		library.RunMenu(scanner)

	}
}
