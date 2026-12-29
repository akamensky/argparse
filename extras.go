package argparse

import "strings"

func getLastLine(input string) string {
	slice := strings.Split(input, "\n")
	return slice[len(slice)-1]
}

func addToLastLine(base string, add string, width int, padding int, canSplit bool) string {
	// Wrap each explicit line separately at the same column as the first.
	if strings.Contains(add, "\n") {
		lines := strings.Split(add, "\n")
		indent := strings.Repeat(" ", len(getLastLine(base))+1)
		lines[0] = addToLastLine(base, lines[0], width, padding, canSplit)
		for i := 1; i < len(lines); i++ {
			if lines[i] == "" {
				continue
			}
			words := strings.Split(lines[i], " ")
			lines[i] = indent + words[0]
			for _, word := range words[1:] {
				lines[i] = addToLastLine(lines[i], word, width, len(indent)-1, false)
			}
		}
		return strings.Join(lines, "\n")
	}

	// If last line has less than 10% space left, do not try to fill in by splitting else just try to split
	hasTen := (width - len(getLastLine(base))) > width/10
	if len(getLastLine(base)+" "+add) >= width {
		if hasTen && canSplit {
			adds := strings.Split(add, " ")
			for _, v := range adds {
				base = addToLastLine(base, v, width, padding, false)
			}
			return base
		}
		base = base + "\n" + strings.Repeat(" ", padding)
	}
	base = base + " " + add
	return base
}
