package main

import (
	"bufio"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	flag "github.com/spf13/pflag"
)

var exe = filepath.Base(os.Args[0])

var File = flag.StringP("file", "f", "", "Path to the JSON file to read.")
var Act = flag.BoolP("act", "a", false,
	"If true, the programme will go through each entry and allow the user to delete one of the duplicates.")

type Dedup struct {
	Dupes [][][]string `json:"dupes"`
}

func printHelp() {
	fmt.Printf("Usage: %s [OPTIONS] [-f|--file] <filename>\n\nOptions:\n", exe)
	flag.PrintDefaults()
}

func main() {
	flag.Usage = printHelp
	flag.Parse()

	contents, err := os.ReadFile(flag.Args()[0])
	if err != nil {
		panic(err)
	}
	dedup := Dedup{}
	if err = json.Unmarshal(contents, &dedup); err != nil {
		panic(err)
	}
	reader := bufio.NewReader(os.Stdin)

	for i, set := range dedup.Dupes {
		fmt.Printf("\033[92mDuplicate Set % 4d\033[0m\n", i+1)
		for j, subset := range set {
			for _, entry := range subset {
				entry = strings.TrimPrefix(subset[0], `\\?\`)
				fmt.Printf("    %d: %s\n", j+1, entry)
			}
		}
		if *Act {
			fmt.Println("Enter number of entry to delete, or leave blank to continue without deleting:")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			toDelete, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				fmt.Printf("\033[31mInvalid input\033[0m\n")
				continue
			}
			toDel := int(toDelete - 1)
			if toDel >= 0 && toDel < len(set) {
				_ = os.Remove(set[toDel][0])
			} else {
				fmt.Printf("\033[31mInvalid input: '%d'\033[0m\n", toDel)
				continue
			}
		}
	}
}
