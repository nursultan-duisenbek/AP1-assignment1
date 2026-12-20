package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/nursultan-duisenbek/assignment1/bank"
	"github.com/nursultan-duisenbek/assignment1/company"
	"github.com/nursultan-duisenbek/assignment1/library"
	"github.com/nursultan-duisenbek/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("=== Main menu ===")
		fmt.Println("1. Library 2. Shapes 3. Company 4. Bank 0. Exit")
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			return
		}
		switch strings.TrimSpace(line) {
		case "1":
			library.Run(reader)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run(reader)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
