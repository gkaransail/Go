package main

import (
    "fmt"
    "log"

    "github.com/xuri/excelize/v2"
)

func main() {
    // 1. Open the spreadsheet
    f, err := excelize.OpenFile("data.xlsx")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    // 2. Get all rows from a specific sheet
    rows, err := f.GetRows("Sheet1")
    if err != nil {
        log.Fatal(err)
    }

    // 3. Iterate over the rows and columns
    for _, row := range rows {
        for _, colCell := range row {
            fmt.Print(colCell, "\t")
        }
        fmt.Println()
    }
}
