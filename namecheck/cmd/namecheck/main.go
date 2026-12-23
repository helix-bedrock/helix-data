// Command namecheck lists the string literals in Go code that should have a name (package namecheck).
//
//	namecheck [-v] [-debt] [-by value|place|file|dir] [-pkg part] folder...
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/helix-bedrock/helix-data/namecheck"
)

// What literals are counted by.
const (
	byValue = "value"
	byPlace = "place"
	byFile  = "file"
	byDir   = "dir"
)

func main() {
	verbose := flag.Bool("v", false, "print every literal: file:line, place, value, tab separated")
	debt := flag.Bool("debt", false, "print the lines of a debt file")
	by := flag.String("by", byDir, "count by value, place, file or dir")
	pkg := flag.String("pkg", "", "only packages whose path has this part")
	flag.Parse()
	for _, root := range flag.Args() {
		if err := report(root, *pkg, *by, *verbose, *debt); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

// report prints the literals under root.
func report(root, pkg, by string, verbose, debt bool) error {
	all, err := namecheck.Scan(root)
	if err != nil {
		return err
	}
	n, total := map[string]int{}, 0
	for _, l := range all {
		if !strings.Contains(l.Dir, pkg) {
			continue
		}
		total++
		switch by {
		case byValue:
			n[l.Value]++
		case byPlace:
			n[l.Place]++
		case byFile:
			n[l.File]++
		default:
			n[l.Dir]++
		}
		if verbose {
			fmt.Printf("%s:%d\t%s\t%q\n", l.File, l.Line, l.Place, l.Value)
		}
	}
	keys := make([]string, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	if debt {
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s %d\n", k, n[k])
		}
		return nil
	}
	fmt.Printf("== %s: %d\n", filepath.Base(root), total)
	if verbose {
		return nil
	}
	sort.Slice(keys, func(i, j int) bool {
		if n[keys[i]] != n[keys[j]] {
			return n[keys[i]] > n[keys[j]]
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		fmt.Printf("%6d  %s\n", n[k], k)
	}
	return nil
}
