package scraper

import (
	"github.com/superp00t/jflx/config"
	"github.com/superp00t/jflx/meta"
)

type ScrapeLibraryParams struct {
	TMDB_API_Key string
	OMDB_API_Key string
	Volumes      []config.VolumeConfig
}

func ScrapeLibrary(params *ScrapeLibraryParams) (err error) {
	var s Scraper
	var tmdb meta.Database
	var imdb meta.Database
	tmdb, err = meta.NewDatabaseTMDB(params.TMDB_API_Key, "")
	if err != nil {
		return
	}
	s.databases = append(s.databases, tmdb)
	imdb, err = meta.NewDatabaseIMDB(params.OMDB_API_Key)
	if err != nil {
		return
	}
	s.databases = append(s.databases, imdb)
	err = s.perform_library_scrape(params.Volumes)
	return
}
