package pages

import (
	"furkanbaytekin/data/content"

	"github.com/Elagoht/collage/pkg/collage"
)

// Records is /records, the vinyl shelf records.json lists.
func Records(store *content.Store) (*collage.Page, error) {
	return sectionPage(store, "records", "/records")
}
