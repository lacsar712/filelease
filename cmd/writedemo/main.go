package main

import (
	"fmt"
	"os"

	"example.com/filelease/internal/lease"
)

func main() {
	dir, _ := os.MkdirTemp("", "lease")
	err := lease.WriteAll(dir, map[string]string{"a.txt": "1", "b.txt": "2"})
	fmt.Println(dir, err)
}
