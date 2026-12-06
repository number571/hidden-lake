package settings

import "testing"

func TestSettings(t *testing.T) {
	t.Parallel()

	if GetAppShortNameFMT() != gAppShortNameFMT {
		t.Fatal("get app short name fmt")
	}
}
