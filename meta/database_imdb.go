package meta

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

type DatabaseIMDB struct {
	httpclient http.Client
	apikey     string
}

func NewDatabaseIMDB(apikey string) (t *DatabaseIMDB, err error) {
	t = new(DatabaseIMDB)
	t.apikey = apikey
	return
}

func (d *DatabaseIMDB) Name() string {
	return "imdb"
}

type omdb_response struct {
	Title    string `json:"Title"`
	Year     string `json:"Year"`
	Rated    string `json:"Rated"`
	Released string `json:"Released"`
	Runtime  string `json:"Runtime"`
	Genre    string `json:"Genre"`
	Director string `json:"Director"`
	Writer   string `json:"Writer"`
	Actors   string `json:"Actors"`
	Plot     string `json:"Plot"`
	Language string `json:"Language"`
	Country  string `json:"Country"`
	Awards   string `json:"Awards"`
	Poster   string `json:"Poster"`
	Ratings  []struct {
		Source string `json:"Source"`
		Value  string `json:"Value"`
	} `json:"Ratings"`
	Metascore    string `json:"Metascore"`
	ImdbRating   string `json:"imdbRating"`
	ImdbVotes    string `json:"imdbVotes"`
	ImdbID       string `json:"imdbID"`
	SeriesID     string `json:"seriesID"`
	Type         string `json:"Type"`
	TotalSeasons string `json:"totalSeasons"`
	Response     string `json:"Response"`
	Season       string `json:"Season"`
	Episode      string `json:"Episode"`
}

func (d *DatabaseIMDB) ask_omdb(values url.Values, response *omdb_response) (err error) {
	url := "https://www.omdapi.com/?"
	url += values.Encode()
	var (
		rq *http.Request
		rp *http.Response
	)
	rq, err = http.NewRequest("GET", url, nil)
	if err != nil {
		return
	}
	rp, err = d.httpclient.Do(rq)
	if err != nil {
		return
	}

	j := json.NewDecoder(rp.Body)
	if err = j.Decode(response); err != nil {
		return
	}
	rp.Body.Close()
	return
}

func parse_omdb_date(omdb_date string) (kodi_date string, err error) {
	omdb_time_layout := "02 Jan 2006"
	kodi_time_layout := "2006-01-02"
	var t time.Time

	t, err = time.Parse(omdb_time_layout, omdb_date)
	if err != nil {
		return
	}
	kodi_date = t.Format(kodi_time_layout)
	return
}
