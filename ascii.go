package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	glyphHeight   = 8
	firstRune     = 32
	lastRune      = 126
	expectedRunes = 95
)

func GenerateASCII(input, banner string) (string, error) {
	file := fmt.Sprintf("banners/%s.txt", banner)

	glyphMap, err := loadBanner(file)
	if err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	var output strings.Builder

	for _, line := range lines {

		for row := 0; row < glyphHeight; row++ {
			for _, r := range line {
				if r < firstRune || r > lastRune {
					return "", fmt.Errorf("unsupported char: %q", r)
				}
				output.WriteString(glyphMap[r][row])
			}
			output.WriteString("\n")
		}
	}

	return output.String(), nil
}

func loadBanner(path string) (map[rune][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var glyphSet [][]string
	var glyph []string

	flush := func() {
		if len(glyph) > 0 {
			glyphSet = append(glyphSet, glyph)
			glyph = nil
		}
	}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			flush()
			continue
		}
		glyph = append(glyph, line)
	}
	flush()

	if len(glyphSet) != expectedRunes {
		return nil, fmt.Errorf("expected %d glyphs, got %d", expectedRunes, len(glyphSet))
	}

	glyphMap := make(map[rune][]string, expectedRunes)
	for i, g := range glyphSet {
		if len(g) != glyphHeight {
			return nil, fmt.Errorf("malformed glyph %d", i)
		}
		glyphMap[rune(firstRune+i)] = g
	}

	return glyphMap, nil
}
