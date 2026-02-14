package main

import "fmt"

func main() {
    // A buffered channel holding 2 integers
    ch := make(chan int, 2)

    go func() {
        ch <- 10 // Go copies '10' into the internal buffer
        ch <- 20 // Go copies '20' into the internal buffer
        close(ch)
    }()

    // The main goroutine pulls data out in the exact order it went in
    for val := range ch {
        fmt.Println(val) 
    }
}
