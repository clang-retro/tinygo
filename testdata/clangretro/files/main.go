// Command files checks the command line and file access through the C
// library: create, write, read, ReadAt, O_EXCL and a missing file.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("args:", os.Args[1:])
	err := os.WriteFile("T.TXT", []byte("hello file\n"), 0644)
	fmt.Println("write:", err)
	b, err := os.ReadFile("T.TXT")
	fmt.Printf("read: %q %v\n", b, err)
	f, err := os.Open("T.TXT")
	if err == nil {
		buf := make([]byte, 4)
		n, err := f.ReadAt(buf, 6)
		fmt.Printf("readat: %q %v\n", buf[:n], err)
		f.Close()
	}
	_, err = os.OpenFile("T.TXT", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	fmt.Println("exclusive create fails:", err != nil)
	_, err = os.Open("MISSING.TXT")
	fmt.Println("missing file:", os.IsNotExist(err))
}
