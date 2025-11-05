package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"parking-app/pkg/parking"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input_file>")
		return
	}

	fileName := os.Args[1]
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	manager := &parking.Manager{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		command := parts[0]

		switch command {
		case "create_parking_lot":
			if len(parts) < 2 {
				fmt.Println("Error: missing capacity")
				continue
			}
			capacity, _ := strconv.Atoi(parts[1])
			manager.CreateParkingLot(capacity)

		case "park":
			if len(parts) < 2 {
				fmt.Println("Error: missing registration number")
				continue
			}
			manager.Park(parts[1])

		case "leave":
			if len(parts) < 3 {
				fmt.Println("Error: missing arguments")
				continue
			}
			hours, _ := strconv.Atoi(parts[2])
			manager.Leave(parts[1], hours)

		case "status":
			manager.Status()

		default:
			fmt.Printf("Unknown command: %s\n", command)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading file: %v", err)
	}
}
