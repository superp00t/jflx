package scraper

import (
	"fmt"

	"github.com/superp00t/jflx/meta"
)

type Scraper struct {
	databases []meta.Database
}

func (scraper *Scraper) open_db(name string) (db meta.Database, err error) {
	for _, db = range scraper.databases {
		if db.Name() == name {
			return
		}
	}

	db = nil
	err = fmt.Errorf("scraper: database not found: \"%s\"", name)
	return
}
