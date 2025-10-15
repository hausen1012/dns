package main

import (
    "fmt"
    "os"

    "dns/command"
)

func main() {
    if err := command.Execute(); err != nil {
        fmt.Fprintf(os.Stderr, "%v\n", err)
        //os.Exit(1)

    }
}
