package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

func count(r io.Reader, countLines bool, countBytes bool) int {
	// A scanner is used to read text from a Reader (e.g. files)
	scanner := bufio.NewScanner(r)

	// If the count lines flag id not set, we want to count words
	// so we define the scanner split type to words (default is split by lines)
	if !countLines {
		scanner.Split(bufio.ScanWords)
	}

	// If the count bytes flag is set, we want to count bytes
	if countBytes {
		scanner.Split(bufio.ScanBytes)
	}

	// Defining a counter
	wc := 0

	// For every word or line scanned, increment the counter
	for scanner.Scan() {
		wc++
	}

	// Return the total
	return wc
}

func main() {
	// Defining a boolean flag -l to count linesFlag instead of words
	linesFlag := flag.Bool("l", false, "Count lines")
	// Defining a boolean flag -b to count the number of bytes
	// (counts bytes instead of words/lines when set)
	bytesFlag := flag.Bool("b", false, "Count bytes")

	// Parse flags after all flags are defined
	flag.Parse()

	// Calling the count function to count the number of words
	// received from the Standard Input and printing it out
	fmt.Println(count(os.Stdin, *linesFlag, *bytesFlag))
}
