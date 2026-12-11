package meta

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/superp00t/jflx/meta/nfo"
)

func (d *DatabaseIMDB) process_omdb_tvshow_episode_response(response *omdb_response) (episode *TvshowEpisodeAnswer, err error) {
	episode = new(TvshowEpisodeAnswer)
	episode.Title = response.Title
	episode.Premiered, err = parse_omdb_date(response.Released)
	if err != nil {
		return
	}
	episode.Plot = response.Plot
	episode.Artwork.ThumbURL = response.Poster
	episode.Uniqueids = append(episode.Uniqueids, nfo.ID{Type: "imdb", Default: "true", Text: response.ImdbID})
	episode.Season = response.Season
	episode.Episode = response.Episode
	return
}

func (d *DatabaseIMDB) AskTvshowEpisode(q *EpisodeQuestion) (episode *TvshowEpisodeAnswer, err error) {
	values := make(url.Values)
	values.Set("apikey", d.apikey)
	values.Set("i", fmt.Sprintf("tt%d", q.ShowID))
	values.Set("type", "episode")
	values.Set("Season", strconv.Itoa(q.Season))
	values.Set("Episode", strconv.Itoa(q.Episode))

	var response omdb_response
	if err = d.ask_omdb(values, &response); err != nil {
		return
	}

	episode, err = d.process_omdb_tvshow_episode_response(&response)
	return
}
