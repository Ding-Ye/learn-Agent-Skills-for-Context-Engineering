package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	verbose := flag.Bool("v", false, "print frontmatter and body length")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			"usage: s01 [-v] <path/to/SKILL.md>\n\n"+
				"  Parse one SKILL.md file and print its name + description.\n")
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	skill, err := Parse(flag.Arg(0))
	if err != nil {
		log.Fatalf("parse: %v", err)
	}

	fmt.Printf("name: %s\n", skill.Name)
	fmt.Printf("description: %s\n", skill.Description)
	if *verbose {
		fmt.Printf("body length: %d bytes\n", len(skill.Body))
		fmt.Printf("extra fields: %d\n", len(skill.Extra))
		for k, v := range skill.Extra {
			fmt.Printf("  %s = %v\n", k, v)
		}
	}
}
