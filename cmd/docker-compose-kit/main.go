// cmd/docker-compose-kit/main.go
package main

import (
    "flag"
    "log"
    "os"

    "docker-compose-kit/internal/docker-compose-kit"
)

func main() {
    verbose := flag.Bool("verbose", false, "Enable verbose logging")
    input := flag.String("input", "", "Input file path")
    output := flag.String("output", "", "Output file path")
    flag.Parse()

    app := docker-compose-kit.NewApp(*verbose)
    if err := app.Run(*input, *output); err != nil {
        log.Printf("Error: %v", err)
        os.Exit(1)
    }
}
