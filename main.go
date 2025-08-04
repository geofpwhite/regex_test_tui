package main

import (
	"fmt"
	"regexp"
	"strings"

	"fortio.org/terminal/ansipixels"
	"fortio.org/terminal/ansipixels/tcolor"
)

type position uint

const (
	REGEX position = iota
	TESTSTRING
)

var MATCH tcolor.RGBColor = tcolor.RGBColor{R: 0, G: 60, B: 0}

type state struct {
	AP          *ansipixels.AnsiPixels
	regexString string
	regex       regexp.Regexp
	testString  string
	position    position
	matches     map[string]map[int]int
	validRegex  bool
}

func main() {
	ap := ansipixels.NewAnsiPixels(60)
	ap.Open()
	defer func() {
		ap.MouseTrackingOff()
		ap.MoveCursor(0, ap.H-2)
		ap.ShowCursor()
		ap.Restore()
	}()

	s := &state{
		AP:      ap,
		matches: make(map[string]map[int]int),
	}
	ap.ClearScreen()
	s.Draw()
	ap.OnResize = func() error {
		return nil
	}

	for {
		_, err := ap.ReadOrResizeOrSignalOnce()
		if err != nil {
			panic("can't read/resize/signal")
		}
		if len(ap.Data) == 0 {
			continue
		}
		switch ap.Data[0] {
		case '\x03', '\x1b':
			return
		case '\t':
			s.position = (s.position + 1) % 2
		case '\x7f':
			if s.position == REGEX {
				s.regexString = s.regexString[:max(len(s.regexString)-1, 0)]
			} else {
				s.testString = s.testString[:max(len(s.testString)-1, 0)]
			}
		default:
			if s.position == REGEX {
				s.regexString += string(ap.Data)
			} else {
				s.testString += string(ap.Data)
			}

		}
		s.Evaluate()
		s.Draw()
	}
}

func (s *state) Draw() {
	// re, err := regexp.Compile(s.regexString)
	// if err != nil {
	//
	// }
	s.AP.ClearScreen()
	displayString := ""
	longestTestStringOnNewLine := 0
	if s.validRegex {
		curColor := ""

		for i, char := range s.testString {
			color := tcolor.Black.Background() + tcolor.White.Foreground()

			for _, match := range s.matches {
				for start, end := range match {
					if i >= start && i < end {
						color = tcolor.Green.Foreground()
						if char == ' ' {
							color = tcolor.Green.Background()
						}
						break
					}
				}

			}
			if curColor != color {
				curColor = color
			} else {
				color = ""
			}
			displayString += color + string(s.testString[i])
		}
	} else {
		displayString = s.testString
	}
	displayString += tcolor.Black.Background() + tcolor.White.Foreground()

	s.AP.StartSyncMode()

	for _, str := range strings.Split(strings.ReplaceAll(s.testString, "\r", "\n"), "\n") {
		l := len(str)
		if l > longestTestStringOnNewLine {
			longestTestStringOnNewLine = l
		}
	}
	for i, str := range strings.Split(strings.ReplaceAll(displayString, "\r", "\n"), "\n") {
		s.AP.WriteAtStr((s.AP.W/2 - longestTestStringOnNewLine/2), (s.AP.H/4)+i, str)
	}
	i := 0
	for str, co := range s.matches {
		s.AP.WriteAtStr((s.AP.W/2 - longestTestStringOnNewLine/2), (s.AP.H/3)+i, str)
		s.AP.WriteAtStr((s.AP.W/2 - longestTestStringOnNewLine/2), (s.AP.H/3)+i+1, fmt.Sprintf("%v", co))
		i++
	}
	s.AP.DrawRoundBox(s.AP.W/2-len(s.regexString)/2-2, 4, len(s.regexString)+4, 3)
	s.AP.DrawRoundBox(10, 10, s.AP.W-20, s.AP.H-20)
	s.AP.WriteAtStr(s.AP.W/2-len(s.regexString)/2, 5, tcolor.Black.Background()+s.regexString)

	s.AP.EndSyncMode()

}

func (s *state) Evaluate() {
	clear(s.matches)
	re, err := regexp.Compile(s.regexString)
	if err != nil {
		s.validRegex = false
		return
	}
	s.validRegex = true
	strings := re.FindAllString(s.testString, -1)
	indices := re.FindAllStringIndex(s.testString, -1)
	for i, str := range strings {
		if s.matches[str] == nil {
			s.matches[str] = make(map[int]int)
		}
		s.matches[str][indices[i][0]] = indices[i][1]
	}
}
