package main

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	cueTime = regexp.MustCompile(`^(\d\d):(\d\d):(\d\d)\.\d+ -->`)
	tags    = regexp.MustCompile(`<[^>]*>`)
)

// parseVTT turns YouTube captions into plain text with a [MM:SS] marker per minute.
// Auto-captions "roll": each line is repeated in the next cues, so consecutive duplicates are dropped.
func parseVTT(vtt string) string {
	var b strings.Builder
	last, lastMin := "", -1
	for _, line := range strings.Split(vtt, "\n") {
		line = strings.TrimSpace(line)
		if m := cueTime.FindStringSubmatch(line); m != nil {
			var h, mm, s int
			fmt.Sscan(m[1], &h)
			fmt.Sscan(m[2], &mm)
			fmt.Sscan(m[3], &s)
			if min := h*60 + mm; min != lastMin {
				lastMin = min
				fmt.Fprintf(&b, "\n[%02d:%02d] ", min, s)
			}
			continue
		}
		if line == "" || line == "WEBVTT" || strings.HasPrefix(line, "Kind:") || strings.HasPrefix(line, "Language:") {
			continue
		}
		text := strings.TrimSpace(tags.ReplaceAllString(line, ""))
		if text == "" || text == last {
			continue
		}
		last = text
		b.WriteString(text + " ")
	}
	return strings.TrimSpace(b.String())
}
