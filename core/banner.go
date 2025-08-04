package core

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

const (
	VERSION = "3.6.0"
)

func putAsciiArt(s string) {
	for _, c := range s {
		d := string(c)
		switch string(c) {
		case " ":
			color.Set(color.BgHiWhite)  // Gold background
			d = " "
		case "@":
			color.Set(color.BgYellow)     // White elements
			d = " "
		case "#":
			color.Set(color.BgYellow)    // Darker gold
			d = " "
		case "W":
			color.Set(color.BgHiWhite)   // Bright white
			d = " "
		case "_":
			color.Unset()
			d = " "
		case "\n":
			color.Unset()
		}
		fmt.Print(d)
	}
	color.Unset()
}

func printLogo(s string) {
	for _, c := range s {
		d := string(c)
		switch string(c) {
		case "_":
			color.Set(color.FgHiYellow)  // Gold text
		case "\n":
			color.Unset()
		default:
			color.Set(color.FgHiWhite)   // White text
		}
		fmt.Print(d)
	}
	color.Unset()
}

func printUpdateName() {
	nameClr := color.New(color.FgHiYellow)
	txt := nameClr.Sprintf("             -=[ GPHISH Golden Edition ]=-")
	fmt.Fprintf(color.Output, "%s", txt)
}

func printOneliner1() {
	handleClr := color.New(color.FgHiWhite)
	versionClr := color.New(color.FgHiYellow)
	textClr := color.New(color.FgHiWhite)
	spc := strings.Repeat(" ", 10-len(VERSION))
	txt := textClr.Sprintf("  modified by Goldenfish (") + handleClr.Sprintf("@Goldenf5d") + textClr.Sprintf(")") + spc + textClr.Sprintf("version ") + versionClr.Sprintf("%s", VERSION)
	fmt.Fprintf(color.Output, "%s", txt)
}

func Banner() {
	fmt.Println()

	// Fish-shaped ASCII art
	putAsciiArt("__                                   __\n")
	putAsciiArt("_   @@     @@@@@@@@@@@@@@@@@@@     @@   _")
	printLogo(`       _____    ____    ____  _____  _    _ `)
	fmt.Println()
	putAsciiArt("  @@@@    @@@@@@@@@@@@@@@@@@@@@    @@@@  ")
	printLogo(`     / ____|  / __ \  / __ \|  __ \| |  | |`)
	fmt.Println()
	putAsciiArt("  @@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@  ")
	printLogo(`    | |  __  | |  | || |  | | |__) | |__| |`)
	fmt.Println()
	putAsciiArt("    @@@@@@@@@@###@@@@@@@###@@@@@@@@@@    ")
	printLogo(`    | | |_ | | |  | || |  | |  ___/|  __  |`)
	fmt.Println()
	putAsciiArt("      @@@@@@@#####@@@@@#####@@@@@@@      ")
	printLogo(`    | |__| | | |__| || |__| | |    | |  | |`)
	fmt.Println()
	putAsciiArt("       @@@@@@@###@@@@@@@###@@@@@@@       ")
	printLogo(`     \_____|  \____/  \____/|_|    |_|  |_|`)
	fmt.Println()
	putAsciiArt("      @@@@@@@@@@@@@@@@@@@@@@@@@@@@@      \n")
	putAsciiArt("     @@@@@WW@@@WW@@WWW@@WW@@@WW@@@@@     ")
	printUpdateName()
	fmt.Println()
	putAsciiArt("    @@@@@@WW@@@WW@@WWW@@WW@@@WW@@@@@@    \n")
	putAsciiArt("_   @@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@   _")
	printOneliner1()
	fmt.Println()
	putAsciiArt("__                                   __\n")
	fmt.Println()
}