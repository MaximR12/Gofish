package engine

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func RunUCI() {
	var tokens []string
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		err := scanner.Err()
		if err != nil {
			log.Fatal(err)
		}

		tokens = strings.Fields(scanner.Text())

		if len(tokens) == 0 {
			continue
		}

		switch tokens[0] {
		case "uci":
			fmt.Println("id name Gofish")
			fmt.Println("uciok")
		case "isready":
			fmt.Println("readyok")
		case "quit":
			return
		}
	}
}
