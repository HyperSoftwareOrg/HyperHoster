package workshop

import "testing"

func TestParseID(t *testing.T) {
	cases := map[string]string{
		"2824688072": "2824688072",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=2824688072":                 "2824688072",
		"https://steamcommunity.com/workshop/filedetails/?id=2824688072&searchtext=calamity": "2824688072",
		"steamcommunity.com/sharedfiles/filedetails/?id=123456":                              "123456",
		"  2824688072  ": "2824688072",
		"":               "",
		"not-an-id":      "",
	}
	for in, want := range cases {
		if got := ParseID(in); got != want {
			t.Errorf("ParseID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHumanSize(t *testing.T) {
	cases := map[int64]string{
		512:        "512 B",
		2048:       "2.0 KB",
		353814400:  "337.4 MB",
		1073741824: "1.0 GB",
	}
	for in, want := range cases {
		if got := HumanSize(in); got != want {
			t.Errorf("HumanSize(%d) = %q, want %q", in, got, want)
		}
	}
}
