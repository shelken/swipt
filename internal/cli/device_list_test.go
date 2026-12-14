package cli

import "testing"

func TestDeviceListingSkipsStoredDevicePublishedWithDifferentHostCase(t *testing.T) {
	stored := map[string]string{
		"Shelken14": "http://secret@Shelken14.local:33057",
	}
	listing := &deviceListing{
		stored: stored,
		rows: map[string]*deviceRow{
			"Shelken14": {name: "Shelken14", url: stored["Shelken14"]},
		},
	}

	listing.handle(deviceFoundMsg{
		name:          "Shelken14",
		url:           "http://shelken14.local:33057",
		authenticates: true,
	})

	if len(listing.rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(listing.rows))
	}
}
