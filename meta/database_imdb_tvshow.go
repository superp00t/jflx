package meta

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/superp00t/jflx/meta/nfo"
)

func (d *DatabaseIMDB) process_omdb_tvshow_response(response *omdb_response) (tvshow *TvshowAnswer, err error) {
	tvshow = new(TvshowAnswer)
	tvshow.Title = response.Title
	tvshow.Premiered, err = parse_omdb_date(response.Released)
	if err != nil {
		return
	}
	tvshow.Plot = response.Plot
	tvshow.PosterURL = response.Poster
	tvshow.Uniqueids = append(tvshow.Uniqueids, nfo.ID{Type: "imdb", Default: "true", Text: response.ImdbID})
	tvshow.Season = response.TotalSeasons
	return
}

func (d *DatabaseIMDB) ask_tvshow_by_id(id int) (tvshow *TvshowAnswer, err error) {
	imdb_id := fmt.Sprintf("tt%d", id)
	values := make(url.Values)
	values.Set("apikey", d.apikey)
	values.Set("i", imdb_id)
	values.Set("type", "series")
	values.Set("plot", "short")

	var response omdb_response
	err = d.ask_omdb(values, &response)
	if err != nil {
		return
	}

	tvshow, err = d.process_omdb_tvshow_response(&response)
	return
}

func (d *DatabaseIMDB) ask_tvshow_by_title_year(title string, year int) (tvshow *TvshowAnswer, err error) {
	values := make(url.Values)
	values.Set("apikey", d.apikey)
	values.Set("t", title)
	values.Set("y", strconv.Itoa(year))
	values.Set("type", "series")
	values.Set("plot", "short")

	var response omdb_response
	err = d.ask_omdb(values, &response)
	if err != nil {
		return
	}

	tvshow, err = d.process_omdb_tvshow_response(&response)
	return
}

func (d *DatabaseIMDB) AskTvshow(q *ShowQuestion) (tvshow *TvshowAnswer, err error) {
	if q.HintID != 0 {
		tvshow, err = d.ask_tvshow_by_id(q.HintID)
		return
	}
	tvshow, err = d.ask_tvshow_by_title_year(q.Name, q.Year)
	return
}
