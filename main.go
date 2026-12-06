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

var Act = flag.BoolP("act", "a", false,
	"If true, the programme will go through each entry and allow the user to delete one of the duplicates.")
var Search = flag.StringP("search", "s", "", "Search entries for the given search term")

type KrillStats struct {
	Added                 int `json:"added"`
	Skipped               int `json:"skipped"`
	Dupes                 int `json:"dupes"`
	BytesDeduplicated     int `json:"bytes_deduplicated"`
	Hardlinks             int `json:"hardlinks"`
	BytesSavedByHardlinks int `json:"bytes_saved_by_hardlinks"`
	Reflinks              int `json:"reflinks"`
	BytesSavedByReflinks  int `json:"bytes_saved_by_reflinks"`
}

type KrillScanDuration struct {
	Secs  uint64 `json:"secs"`
	Nanos uint64 `json:"nanos"`
}

type Dedup struct {
	Creator      string            `json:"creator"`
	Dupes        [][][]string      `json:"dupes"`
	Stats        KrillStats        `json:"stats"`
	ScanDuration KrillScanDuration `json:"scanDuration"`
}

func printHelp() {
	fmt.Printf("Usage: %s [OPTIONS] <filename>\n\nOptions:\n", exe)
	flag.PrintDefaults()
}

func write(dedup Dedup, after [][][]string) error {
	dedup.Dupes = after
	output, err := json.Marshal(dedup)
	if err != nil {
		return err
	}
	err = os.WriteFile(flag.Args()[0], output, os.ModePerm)
	return err
}

func main() {
	flag.Usage = printHelp
	flag.Parse()

	if flag.NArg() == 0 {
		printHelp()
		os.Exit(1)
	}
	contents, err := os.ReadFile(flag.Args()[0])
	if err != nil {
		panic(err)
	}
	dedup := Dedup{}
	if err = json.Unmarshal(contents, &dedup); err != nil {
		panic(err)
	}
	reader := bufio.NewReader(os.Stdin)

	var matches [][][]string
	if *Search != "" {
		matches = make([][][]string, 0, len(dedup.Dupes))
		for _, set := range dedup.Dupes {
			for _, subset := range set {
				for _, entry := range subset {
					entry = strings.TrimPrefix(subset[0], `\\?\`)
					if strings.Contains(entry, *Search) {
						matches = append(matches, set)
						goto after
					}
				}
			}
		after:
			continue
		}
	} else {
		matches = dedup.Dupes
	}

	fmt.Printf("Found \033[93m%d\033[0m duplicate sets:\n", len(matches))
	after := make([][][]string, 0, len(matches))
	for i, set := range matches {
		fmt.Printf("\033[92mDuplicate Set % 4d\033[0m\n", i+1)
		for j, subset := range set {
			for _, entry := range subset {
				entry = strings.TrimPrefix(subset[0], `\\?\`)
				fmt.Printf("    %d: %s\n", j+1, entry)
			}
		}
		if *Act {
			fmt.Println("Enter number of entry to delete, leave blank to continue without deleting, or enter q to stop now:")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			if text == "" {
				after = append(after, [][][]string{set}...)
				continue
			}
			if text == "q" {
				break
			}
			toDelete, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				fmt.Printf("\033[31mInvalid input\033[0m\n")
				after = append(after, [][][]string{set}...)
				continue
			}
			toDel := int(toDelete - 1)
			if toDel >= 0 && toDel < len(set) {
				_ = os.Remove(set[toDel][0])
				if len(set) > 2 {
					adjusted := make([][]string, 0, len(set)-1)
					if toDel > 0 {
						adjusted = append(adjusted, set[0:toDel]...)
					}
					if toDel+1 < len(set) {
						adjusted = append(adjusted, set[toDel+1:]...)
					}
					after = append(after, [][][]string{adjusted}...)
				}
			} else {
				fmt.Printf("\033[31mInvalid input: '%d'\033[0m\n", toDel)
				after = append(after, [][][]string{set}...)
				continue
			}
		}
	}
	if *Act && len(matches) != len(after) {
		err = write(dedup, after)
		if err != nil {
			_, _ = fmt.Fprint(os.Stderr, err)
			os.Exit(1)
		}
	}
}
