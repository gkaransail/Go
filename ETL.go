package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
)

// User represents our data model
type User struct {
	ID    string
	Name  string
	Email string
}

func main() {
	// Channels for piping data between stages
	extractChan := make(chan []string)
	transformChan := make(chan User)
	
	var wg sync.WaitGroup

	// 1. EXTRACT: Read from a CSV file
	go func() {
		defer close(extractChan)
		file, err := os.Open("users.csv")
		if err != nil {
			log.Fatalf("failed to open file: %v", err)
		}
		defer file.Close()

		reader := csv.NewReader(file)
		// Skip header
		_, _ = reader.Read() 

		for {
			record, err := reader.Read()
			if err == io.EOF {
				break
			}
			extractChan <- record
		}
	}()

	// 2. TRANSFORM: Process raw strings into a User struct
	// We can spin up multiple workers for transformation
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(transformChan)
		for record := range extractChan {
			// Business Logic: Clean and map data
			user := User{
				ID:    record[0],
				Name:  strings.ToUpper(record[1]), // Normalize name
				Email: strings.ToLower(record[2]), // Normalize email
			}
			transformChan <- user
		}
	}()

	// 3. LOAD: "Save" to a destination (e.g., Database or API)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for user := range transformChan {
			// Mock DB Insert
			fmt.Printf("Loading into DB: ID=%s, Name=%s, Email=%s\n", user.ID, user.Name, user.Email)
		}
	}()

	wg.Wait()
	fmt.Println("ETL Process Completed Successfully.")
}
