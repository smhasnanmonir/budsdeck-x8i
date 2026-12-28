package transport

import "testing"

func TestNormalizeAddress(t *testing.T) {
	good := map[string]string{
		"12:34:56:78:9A:BC":     "12:34:56:78:9a:bc",
		"123456789abc":          "12:34:56:78:9a:bc",
		"12-34-56-78-9A-BC":     "12:34:56:78:9a:bc",
		"  12:34:56:78:9A:BC  ": "12:34:56:78:9a:bc",
	}
	for in, want := range good {
		got, err := NormalizeAddress(in)
		if err != nil || got != want {
			t.Errorf("NormalizeAddress(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "12:34", "12:34:81:40:9F:3G", "12:34:56:78:9A:BC:00"} {
		if _, err := NormalizeAddress(bad); err == nil {
			t.Errorf("NormalizeAddress(%q) succeeded, want error", bad)
		}
	}
}

func TestFormatAddress(t *testing.T) {
	if got := FormatAddress(0x123456789ABC); got != "12:34:56:78:9A:BC" {
		t.Errorf("FormatAddress = %q", got)
	}
}

func TestSortDevices(t *testing.T) {
	devs := []Device{
		{ID: "1", Name: "Zed Buds"},
		{ID: "2", Name: "HONOR CHOICE Earbuds X8i", Recommended: true},
		{ID: "3", Name: "Alpha Buds", Connected: true},
		{ID: "4", Name: "Beta Buds"},
	}
	SortDevices(devs)
	want := []string{"2", "3", "4", "1"}
	for i, id := range want {
		if devs[i].ID != id {
			t.Fatalf("order = %v, want %v", devs, want)
		}
	}
}
