package rsssite

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/mmcdole/gofeed"
)

var sizePattern = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(TB|TiB|GB|GiB|MB|MiB|KB|KiB|B)\b`)

// parseItemSize extracts a torrent/video size when the RSS source exposes it.
// Different sources use different fields, so this accepts enclosure lengths,
// custom tags such as AniBT fileSize, and size text in title/description.
func parseItemSize(item *gofeed.Item) int64 {
	if item == nil {
		return 0
	}
	for key, value := range item.Custom {
		lower := strings.ToLower(key)
		if !strings.Contains(lower, "size") {
			continue
		}
		if n := parseSizeNumber(value); n > 0 {
			return n
		}
	}
	for _, enclosure := range item.Enclosures {
		if n := parseSizeNumber(enclosure.Length); n > 0 {
			return n
		}
	}
	for _, text := range []string{item.Title, item.Description, item.Content} {
		if match := sizePattern.FindStringSubmatch(text); len(match) == 3 {
			if n := parseSizeNumber(match[1] + " " + match[2]); n > 0 {
				return n
			}
		}
	}
	return 0
}

func parseSizeNumber(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	lower := strings.ToLower(value)
	multiplier := int64(1)
	for _, suffix := range []struct {
		unit string
		mult int64
	}{
		{"tib", 1 << 40}, {"tb", 1 << 40},
		{"gib", 1 << 30}, {"gb", 1 << 30},
		{"mib", 1 << 20}, {"mb", 1 << 20},
		{"kib", 1 << 10}, {"kb", 1 << 10},
		{"b", 1},
	} {
		if strings.HasSuffix(lower, suffix.unit) {
			lower = strings.TrimSpace(strings.TrimSuffix(lower, suffix.unit))
			multiplier = suffix.mult
			break
		}
	}
	number, err := strconv.ParseFloat(lower, 64)
	if err != nil || number <= 0 {
		return 0
	}
	return int64(number * float64(multiplier))
}
