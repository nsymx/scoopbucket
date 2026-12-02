package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/nsymx/scoopbucket/termenv"
)

var (
	name    = "scoopbucket"
	version = "dev"
	docsUrl = "https://github.com/nsymx/scoopbucket/blob/main/docs/termenv-guide.md"
)

func greeter() {
	fmt.Println(termenv.GreeterStyle.Render(
		"Welcome to", name, "!"))
}

func main() {
	termenv.DetectOS()
	termenv.ClearScreen()

	helpFlag := flag.Bool("h", false, "Show help")
	versionFlag := flag.Bool("v", false, "Print latest version")

	flag.Parse()

	if *helpFlag {
		fmt.Println()
		fmt.Println("", name, "help:")
		fmt.Println()

		fmt.Println("", "-h", "-", "Show this message")
		fmt.Println("", "-v", "-", "Print latest version")
		os.Exit(0)
	}

	if *versionFlag {
		fmt.Println()
		fmt.Println(termenv.BasicTextStyle.Render(
			"", name), "-", strings.TrimSpace(version))

		os.Exit(0)
	}

	greeter()

	fmt.Println(termenv.AlphaTextStyle.Render("", " ==> You are currently using the binary."))
	fmt.Println(termenv.AlphaTextStyle.Render("", " ==> Use -h flag to bring up help message"))

	fmt.Println()
	fmt.Println(termenv.BasicTextStyle.Render("", " Full Documentation:",
		"\n", termenv.AlphaTextStyle.Render("", docsUrl)))
}
