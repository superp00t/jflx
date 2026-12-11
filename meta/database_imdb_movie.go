package meta

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/superp00t/jflx/meta/nfo"
)

func (d *DatabaseIMDB) process_omdb_movie_response(response *omdb_response) (a *MovieAnswer, err error) {
	a = new(MovieAnswer)
	a.Title = response.Title
	a.Premiered, err = parse_omdb_date(response.Released)
	if err != nil {
		return
	}
	a.Plot = response.Plot
	a.PosterURL = response.Poster
	a.Country = response.Country
	a.Uniqueids = append(a.Uniqueids, nfo.ID{Type: "imdb", Default: "true", Text: response.ImdbID})
	return
}

func (d *DatabaseIMDB) ask_movie_by_id(id int) (a *MovieAnswer, err error) {
	imdb_id := fmt.Sprintf("tt%d", id)
	values := make(url.Values)
	values.Set("apikey", d.apikey)
	values.Set("i", imdb_id)
	values.Set("type", "movie")
	values.Set("plot", "short")

	var response omdb_response
	err = d.ask_omdb(values, &response)
	if err != nil {
		return
	}

	a, err = d.process_omdb_movie_response(&response)
	return
}

func (d *DatabaseIMDB) ask_movie_by_title_year(title string, year int) (a *MovieAnswer, err error) {
	values := make(url.Values)
	values.Set("apikey", d.apikey)
	values.Set("t", title)
	values.Set("y", strconv.Itoa(year))
	values.Set("type", "movie")
	values.Set("plot", "short")

	var response omdb_response
	err = d.ask_omdb(values, &response)
	if err != nil {
		return
	}

	a, err = d.process_omdb_movie_response(&response)
	return
}

func (d *DatabaseIMDB) AskMovie(q *ShowQuestion) (a *MovieAnswer, err error) {
	if q.HintID != 0 {
		a, err = d.ask_movie_by_id(q.HintID)
		return
	}
	a, err = d.ask_movie_by_title_year(q.Name, q.Year)
	return
}
