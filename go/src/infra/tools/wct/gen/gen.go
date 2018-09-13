package main

// This command generates a compiled-in version of index.html so
// that the wct binary can serve it without external file dependencies.

import (
	"io"
	"os"
)

func main() {
	in, _ := os.Open("./index.html")
	defer in.Close()
	out, _ := os.Create("index.go")
	defer out.Close()
	out.Write([]byte("package main\n\nconst (\n"))
	out.Write([]byte("\tindexHTML = `"))
	io.Copy(out, in)
	out.Write([]byte("`\n"))
	out.Write([]byte(")\n"))
}
