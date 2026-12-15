package rsssite

import (
	"testing"

	"github.com/mmcdole/gofeed"
)

func TestParseItemSize(t *testing.T) {
	cases := []struct {
		name string
		item *gofeed.Item
		want int64
	}{
		{"anibt custom", &gofeed.Item{Custom: map[string]string{"fileSize": "515355116"}}, 515355116},
		{"enclosure", &gofeed.Item{Enclosures: []*gofeed.Enclosure{{Length: "1048576"}}}, 1048576},
		{"description", &gofeed.Item{Description: "文件大小 1.5 GB"}, 1610612736},
		{"no size", &gofeed.Item{Title: "第 01 集"}, 0},
	}
	for _, tc := range cases {
		if got := parseItemSize(tc.item); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
