package app

import (
	"cinemareg/internal/cinemareg/domain/model"
)

func toMovieData(movie model.Movie) MovieData {
	return MovieData{
		ID:            movie.ID(),
		AccountID:     movie.AccountID(),
		Title:         movie.Title(),
		OriginalTitle: movie.OriginalTitle(),
		Year:          movie.Year(),
		Genres:        movie.Genres(),
		Director:      movie.Director(),
		Description:   movie.Description(),
		PosterURL:     movie.PosterURL(),
		ExternalID:    movie.ExternalID(),
		Status:        string(movie.Status()),
		Rating:        movie.Rating(),
		CreatedAt:     movie.CreatedAt(),
		UpdatedAt:     movie.UpdatedAt(),
	}
}

func toNoteData(note model.Note) NoteData {
	return NoteData{
		ID:        note.ID(),
		MovieID:   note.MovieID(),
		Body:      note.Body(),
		CreatedAt: note.CreatedAt(),
		UpdatedAt: note.UpdatedAt(),
	}
}

func toWatchLinkData(link model.WatchLink) WatchLinkData {
	return WatchLinkData{
		ID:        link.ID(),
		MovieID:   link.MovieID(),
		URL:       link.URL(),
		Kind:      string(link.Kind()),
		Label:     link.Label(),
		IsPrimary: link.IsPrimary(),
		CreatedAt: link.CreatedAt(),
	}
}

func toSuggestionData(suggestion Suggestion) SuggestionData {
	return SuggestionData(suggestion)
}
