package integration_tests

import (
	"net/http"
	"strings"
	"testing"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/distributed-programming-2026/lib/common/testenv"

	accountinternalapi "account/api/server/internalapi"
	cinemaregevents "cinemareg/api/events"
	internalapi "cinemareg/api/server/internalapi"
	"cinemareg/api/server/publicapi"
)

const genreSciFi = "sci-fi"

func publicClient(t *testing.T) *publicapi.ClientWithResponses {
	t.Helper()
	client, err := publicapi.NewClientWithResponses("http://" + env.App("cinemareg").HTTPAddress)
	require.NoError(t, err)
	return client
}

func accountID() openapitypes.UUID {
	return openapitypes.UUID(uuid.NewV7())
}

func createAccount(t *testing.T, email, name string) openapitypes.UUID {
	t.Helper()
	connection, err := grpc.NewClient(env.App("account").GRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	response, err := accountinternalapi.NewAccountServiceClient(connection).CreateAccount(t.Context(),
		&accountinternalapi.CreateAccountRequest{Email: email, Name: name}, grpc.WaitForReady(true))
	require.NoError(t, err)
	id, err := uuid.Parse(response.AccountID)
	require.NoError(t, err)
	return openapitypes.UUID(id)
}

func addMovie(t *testing.T, client *publicapi.ClientWithResponses, account openapitypes.UUID, title string) publicapi.Movie {
	t.Helper()
	response, err := client.AddMovieWithResponse(t.Context(), &publicapi.AddMovieParams{XAccountID: account},
		publicapi.AddMovieJSONRequestBody{Title: title})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
	return *response.JSON201
}

func TestAddAndListMovies(t *testing.T) {
	client := publicClient(t)
	account := accountID()

	movie := addMovie(t, client, account, "Матрица")
	require.Equal(t, "Матрица", movie.Title)
	require.Equal(t, publicapi.Planned, movie.Status)
	require.Nil(t, movie.Rating)
	require.False(t, movie.CreatedAt.IsZero())

	envelope, created := testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.MovieAdded) bool {
		return e.MovieID == movie.Id.String()
	})
	require.Equal(t, account.String(), created.AccountID)
	require.Equal(t, "Матрица", created.Title)
	require.Equal(t, "planned", created.Status)
	require.Equal(t, "cinemareg", envelope.Producer())

	testenv.Eventually(t, func() bool {
		return strings.Contains(env.App("cinemareg").Logs.String(), "event received") &&
			strings.Contains(env.App("cinemareg").Logs.String(), envelope.ID())
	})

	list, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, list.StatusCode(), string(list.Body))
	require.Len(t, list.JSON200.Items, 1)
	require.Equal(t, movie.Id, list.JSON200.Items[0].Id)
	require.Equal(t, 1, list.JSON200.Total)

	other := accountID()
	foreign, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{XAccountID: other})
	require.NoError(t, err)
	require.Empty(t, foreign.JSON200.Items)
	require.Equal(t, 0, foreign.JSON200.Total)
}

func TestMovieLifecycle(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	movie := addMovie(t, client, account, "Начало")

	genres := []string{genreSciFi}
	updated, err := client.UpdateMovieWithResponse(t.Context(), movie.Id, &publicapi.UpdateMovieParams{XAccountID: account}, publicapi.UpdateMovieJSONRequestBody{
		Status: statusPointer(publicapi.Watching),
		Genres: &genres,
		Year:   intPointer(2010),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, updated.StatusCode(), string(updated.Body))
	require.Equal(t, publicapi.Watching, updated.JSON200.Status)
	require.Equal(t, 2010, *updated.JSON200.Year)
	require.Equal(t, []string{"sci-fi"}, *updated.JSON200.Genres)

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.MovieUpdated) bool {
		return e.MovieID == movie.Id.String() && e.Status == "watching"
	})

	fetched, err := client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, fetched.StatusCode())
	require.Equal(t, publicapi.Watching, fetched.JSON200.Status)
	require.Empty(t, fetched.JSON200.Notes)
	require.Empty(t, fetched.JSON200.Links)

	deleted, err := client.DeleteMovieWithResponse(t.Context(), movie.Id, &publicapi.DeleteMovieParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, deleted.StatusCode())

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.MovieRemoved) bool {
		return e.MovieID == movie.Id.String()
	})

	missing, err := client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, missing.StatusCode())
	require.Equal(t, "movie_not_found", missing.JSON404.Code)
}

func TestMovieIsolationAndValidation(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	movie := addMovie(t, client, account, "Начало")

	other := accountID()
	foreign, err := client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: other})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, foreign.StatusCode())

	invalid, err := client.AddMovieWithResponse(t.Context(), &publicapi.AddMovieParams{XAccountID: account},
		publicapi.AddMovieJSONRequestBody{Title: " "})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalid.StatusCode())
	require.Equal(t, "invalid_request", invalid.JSON400.Code)

	invalidYear, err := client.AddMovieWithResponse(t.Context(), &publicapi.AddMovieParams{XAccountID: account},
		publicapi.AddMovieJSONRequestBody{Title: "Ок", Year: intPointer(1800)})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalidYear.StatusCode())

	anonymous, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
		"http://"+env.App("cinemareg").HTTPAddress+"/api/public/v1/movies", http.NoBody)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(anonymous)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusBadRequest, response.StatusCode)
}

func TestListFiltersAndSorting(t *testing.T) {
	client := publicClient(t)
	account := accountID()

	first := addMovie(t, client, account, "Матрица")
	second := addMovie(t, client, account, "Начало")
	third := addMovie(t, client, account, "Интерстеллар")

	patch, err := client.UpdateMovieWithResponse(t.Context(), second.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Status: statusPointer(publicapi.Watched)})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, patch.StatusCode(), string(patch.Body))

	byStatus, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Status:     statusPointer(publicapi.Watched),
	})
	require.NoError(t, err)
	require.Len(t, byStatus.JSON200.Items, 1)
	require.Equal(t, second.Id, byStatus.JSON200.Items[0].Id)

	genres := []string{genreSciFi}
	genrePatch, err := client.UpdateMovieWithResponse(t.Context(), first.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Genres: &genres})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, genrePatch.StatusCode(), string(genrePatch.Body))

	byGenre, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Genre:      genrePointer(genreSciFi),
	})
	require.NoError(t, err)
	require.Len(t, byGenre.JSON200.Items, 1)
	require.Equal(t, first.Id, byGenre.JSON200.Items[0].Id)

	byTitle, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Sort:       sortPointer(publicapi.Title),
		Order:      orderPointer(publicapi.Asc),
	})
	require.NoError(t, err)
	require.Equal(t, 3, byTitle.JSON200.Total)
	require.Equal(t, "Интерстеллар", byTitle.JSON200.Items[0].Title)
	require.Equal(t, "Матрица", byTitle.JSON200.Items[1].Title)
	require.Equal(t, "Начало", byTitle.JSON200.Items[2].Title)

	paged, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Limit:      intPointer(2),
		Offset:     intPointer(1),
	})
	require.NoError(t, err)
	require.Len(t, paged.JSON200.Items, 2)
	require.Equal(t, 3, paged.JSON200.Total)

	for _, entry := range []struct {
		movie publicapi.Movie
		year  int
	}{
		{first, 1999}, {second, 2010}, {third, 2014},
	} {
		patch, err := client.UpdateMovieWithResponse(t.Context(), entry.movie.Id, &publicapi.UpdateMovieParams{XAccountID: account},
			publicapi.UpdateMovieJSONRequestBody{Year: &entry.year})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, patch.StatusCode(), string(patch.Body))
	}
	byYear, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Sort:       sortPointer(publicapi.Year),
	})
	require.NoError(t, err)
	require.Equal(t, 3, byYear.JSON200.Total)
	require.Equal(t, "Интерстеллар", byYear.JSON200.Items[0].Title)
	require.Equal(t, "Начало", byYear.JSON200.Items[1].Title)
	require.Equal(t, "Матрица", byYear.JSON200.Items[2].Title)

	invalidSort, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Sort:       sortPointer("bogus"),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalidSort.StatusCode())

	require.Equal(t, third.Id, byTitle.JSON200.Items[0].Id)
}

func TestInternalGetMovie(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	movie := addMovie(t, client, account, "Матрица")

	info, err := grpcClient(t).GetMovie(t.Context(), &internalapi.GetMovieRequest{
		MovieID:   movie.Id.String(),
		AccountID: account.String(),
	})
	require.NoError(t, err)
	require.Equal(t, "Матрица", info.Title)
	require.Equal(t, "planned", info.Status)

	_, err = grpcClient(t).GetMovie(t.Context(), &internalapi.GetMovieRequest{
		MovieID:   movie.Id.String(),
		AccountID: accountID().String(),
	})
	require.Equal(t, codes.NotFound, grpcCode(err))
}

func TestRatingAndStats(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	movie := addMovie(t, client, account, "Матрица")

	rated, err := client.UpdateMovieWithResponse(t.Context(), movie.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Rating: intPointer(8)})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rated.StatusCode(), string(rated.Body))
	require.NotNil(t, rated.JSON200.Rating)
	require.Equal(t, 8, *rated.JSON200.Rating)

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.MovieRated) bool {
		return e.MovieID == movie.Id.String() && e.Rating == 8
	})

	cleared, err := client.UpdateMovieWithResponse(t.Context(), movie.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Rating: intPointer(0)})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, cleared.StatusCode(), string(cleared.Body))
	require.Nil(t, cleared.JSON200.Rating)

	rated, err = client.UpdateMovieWithResponse(t.Context(), movie.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Rating: intPointer(7)})
	require.NoError(t, err)
	require.NotNil(t, rated.JSON200.Rating)

	stats, err := client.GetCatalogStatsWithResponse(t.Context(), &publicapi.GetCatalogStatsParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, stats.StatusCode(), string(stats.Body))
	require.Equal(t, 1, stats.JSON200.Total)
	require.Equal(t, 1, stats.JSON200.ByStatus.Planned)
	require.NotNil(t, stats.JSON200.AverageRating)
	require.InDelta(t, 7.0, *stats.JSON200.AverageRating, 0.001)
	require.Nil(t, stats.JSON200.AverageRatingSince)

	invalid, err := client.UpdateMovieWithResponse(t.Context(), movie.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Rating: intPointer(11)})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalid.StatusCode())
}

func TestNotes(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	movie := addMovie(t, client, account, "Матрица")

	created, err := client.AddNoteWithResponse(t.Context(), movie.Id, &publicapi.AddNoteParams{XAccountID: account},
		publicapi.AddNoteJSONRequestBody{Body: "  Неон очень красивый "})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, created.StatusCode(), string(created.Body))
	require.Equal(t, "Неон очень красивый", created.JSON201.Body)

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.NoteAdded) bool {
		return e.MovieID == movie.Id.String() && e.NoteID == created.JSON201.Id.String()
	})

	updated, err := client.UpdateNoteWithResponse(t.Context(), movie.Id, created.JSON201.Id, &publicapi.UpdateNoteParams{XAccountID: account},
		publicapi.UpdateNoteJSONRequestBody{Body: "Обновлённая заметка"})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, updated.StatusCode(), string(updated.Body))
	require.Equal(t, "Обновлённая заметка", updated.JSON200.Body)

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.NoteUpdated) bool {
		return e.NoteID == created.JSON201.Id.String()
	})

	fetched, err := client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: account})
	require.NoError(t, err)
	require.Len(t, fetched.JSON200.Notes, 1)
	require.Equal(t, "Обновлённая заметка", fetched.JSON200.Notes[0].Body)

	search, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Q:          genrePointer("заметка"),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, search.StatusCode(), string(search.Body))
	require.Len(t, search.JSON200.Items, 1)
	require.Equal(t, movie.Id, search.JSON200.Items[0].Id)

	removed, err := client.DeleteNoteWithResponse(t.Context(), movie.Id, created.JSON201.Id, &publicapi.DeleteNoteParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, removed.StatusCode())

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.NoteRemoved) bool {
		return e.NoteID == created.JSON201.Id.String()
	})

	fetched, err = client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: account})
	require.NoError(t, err)
	require.Empty(t, fetched.JSON200.Notes)

	missing, err := client.DeleteNoteWithResponse(t.Context(), movie.Id, created.JSON201.Id, &publicapi.DeleteNoteParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, missing.StatusCode())
	require.Equal(t, "note_not_found", missing.JSON404.Code)
}

func TestFulltextSearch(t *testing.T) {
	client := publicClient(t)
	account := accountID()

	matrix := addMovie(t, client, account, "Матрица")
	description := "Фильм про симуляцию и виртуальную реальность"
	_, err := client.UpdateMovieWithResponse(t.Context(), matrix.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Description: &description})
	require.NoError(t, err)

	inception := addMovie(t, client, account, "Начало")

	byTitle, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Q:          genrePointer("Матрица"),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, byTitle.StatusCode(), string(byTitle.Body))
	require.Len(t, byTitle.JSON200.Items, 1)
	require.Equal(t, matrix.Id, byTitle.JSON200.Items[0].Id)

	byDescription, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		Q:          genrePointer("виртуальную"),
	})
	require.NoError(t, err)
	require.Len(t, byDescription.JSON200.Items, 1)
	require.Equal(t, matrix.Id, byDescription.JSON200.Items[0].Id)

	byMinRating, err := client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		MinRating:  intPointer(5),
	})
	require.NoError(t, err)
	require.Empty(t, byMinRating.JSON200.Items)

	_, err = client.UpdateMovieWithResponse(t.Context(), inception.Id, &publicapi.UpdateMovieParams{XAccountID: account},
		publicapi.UpdateMovieJSONRequestBody{Rating: intPointer(9)})
	require.NoError(t, err)

	byMinRating, err = client.ListMoviesWithResponse(t.Context(), &publicapi.ListMoviesParams{
		XAccountID: account,
		MinRating:  intPointer(5),
	})
	require.NoError(t, err)
	require.Len(t, byMinRating.JSON200.Items, 1)
	require.Equal(t, inception.Id, byMinRating.JSON200.Items[0].Id)
}

func TestWatchLinks(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	movie := addMovie(t, client, account, "Матрица")

	primaryKind := publicapi.WatchLinkCreateKindStreaming
	created, err := client.AddWatchLinkWithResponse(t.Context(), movie.Id, &publicapi.AddWatchLinkParams{XAccountID: account},
		publicapi.AddWatchLinkJSONRequestBody{
			Url:       "https://kino.example/matrix",
			Kind:      &primaryKind,
			Label:     genrePointer("Kino Example"),
			IsPrimary: boolPointer(true),
		})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, created.StatusCode(), string(created.Body))
	require.True(t, created.JSON201.IsPrimary)
	require.Equal(t, publicapi.WatchLinkKindStreaming, created.JSON201.Kind)

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.WatchLinkAdded) bool {
		return e.WatchLinkID == created.JSON201.Id.String() && e.URL == "https://kino.example/matrix"
	})

	trailerKind := publicapi.WatchLinkCreateKindTrailer
	second, err := client.AddWatchLinkWithResponse(t.Context(), movie.Id, &publicapi.AddWatchLinkParams{XAccountID: account},
		publicapi.AddWatchLinkJSONRequestBody{Url: "https://trailer.example/matrix", Kind: &trailerKind})
	require.NoError(t, err)
	require.False(t, second.JSON201.IsPrimary)

	fetched, err := client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: account})
	require.NoError(t, err)
	require.Len(t, fetched.JSON200.Links, 2)
	require.True(t, fetched.JSON200.Links[0].IsPrimary)

	primary := true
	updated, err := client.UpdateWatchLinkWithResponse(t.Context(), movie.Id, second.JSON201.Id, &publicapi.UpdateWatchLinkParams{XAccountID: account},
		publicapi.UpdateWatchLinkJSONRequestBody{IsPrimary: &primary})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, updated.StatusCode(), string(updated.Body))
	require.True(t, updated.JSON200.IsPrimary)

	fetched, err = client.GetMovieWithResponse(t.Context(), movie.Id, &publicapi.GetMovieParams{XAccountID: account})
	require.NoError(t, err)
	for _, link := range fetched.JSON200.Links {
		expectedPrimary := link.Id == second.JSON201.Id
		require.Equal(t, expectedPrimary, link.IsPrimary)
	}

	removed, err := client.DeleteWatchLinkWithResponse(t.Context(), movie.Id, second.JSON201.Id, &publicapi.DeleteWatchLinkParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, removed.StatusCode())

	testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.WatchLinkRemoved) bool {
		return e.WatchLinkID == second.JSON201.Id.String()
	})

	missing, err := client.DeleteWatchLinkWithResponse(t.Context(), movie.Id, second.JSON201.Id, &publicapi.DeleteWatchLinkParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, missing.StatusCode())
	require.Equal(t, "watch_link_not_found", missing.JSON404.Code)

	invalid, err := client.AddWatchLinkWithResponse(t.Context(), movie.Id, &publicapi.AddWatchLinkParams{XAccountID: account},
		publicapi.AddWatchLinkJSONRequestBody{Url: "not-a-url"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalid.StatusCode())
}

func TestSuggestFallback(t *testing.T) {
	client := publicClient(t)
	account := accountID()

	suggestions, err := client.SuggestMoviesWithResponse(t.Context(), &publicapi.SuggestMoviesParams{
		XAccountID: account,
		Q:          "Матрица",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, suggestions.StatusCode(), string(suggestions.Body))
	require.Empty(t, suggestions.JSON200.Items)

	created, err := client.AddMovieWithResponse(t.Context(), &publicapi.AddMovieParams{XAccountID: account},
		publicapi.AddMovieJSONRequestBody{
			Title:      "Матрица",
			ExternalId: genrePointer("tmdb:603"),
		})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, created.StatusCode(), string(created.Body))
	require.Equal(t, "Матрица", created.JSON201.Title)
	require.Nil(t, created.JSON201.PosterUrl)

	emptyQuery, err := client.SuggestMoviesWithResponse(t.Context(), &publicapi.SuggestMoviesParams{
		XAccountID: account,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, emptyQuery.StatusCode())
	require.Empty(t, emptyQuery.JSON200.Items)
}

func TestRecommendMovie(t *testing.T) {
	client := publicClient(t)
	owner := createAccount(t, "recommend-owner@example.com", "Владелец")
	movie := addMovie(t, client, owner, "Матрица")

	recipient := createAccount(t, "recommend-recipient@example.com", "Получатель")
	stranger := createAccount(t, "recommend-stranger@example.com", "Посторонний")
	response, err := client.RecommendMovieWithResponse(t.Context(), movie.Id, &publicapi.RecommendMovieParams{XAccountID: owner},
		publicapi.RecommendMovieJSONRequestBody{AccountIds: []openapitypes.UUID{recipient, owner, recipient, stranger}})
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, response.StatusCode(), string(response.Body))

	envelope, recommended := testenv.RequireEvent(t, env.App("cinemareg"), func(e *cinemaregevents.MovieRecommended) bool {
		return e.MovieID == movie.Id.String()
	})
	require.Equal(t, owner.String(), recommended.AccountID)
	require.Equal(t, "Владелец", recommended.OwnerName)
	require.Equal(t, movie.Title, recommended.GetMovie().GetTitle())
	require.Equal(t, []string{recipient.String(), stranger.String()}, recipientIDs(recommended.Recipients))
	require.Equal(t, []string{"recommend-recipient@example.com", "recommend-stranger@example.com"}, recipientEmails(recommended.Recipients))
	require.Equal(t, "cinemareg", envelope.Producer())

	empty, err := client.RecommendMovieWithResponse(t.Context(), movie.Id, &publicapi.RecommendMovieParams{XAccountID: owner},
		publicapi.RecommendMovieJSONRequestBody{AccountIds: []openapitypes.UUID{owner}})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, empty.StatusCode(), string(empty.Body))

	foreign := addMovie(t, client, stranger, "Начало")
	forbidden, err := client.RecommendMovieWithResponse(t.Context(), foreign.Id, &publicapi.RecommendMovieParams{XAccountID: owner},
		publicapi.RecommendMovieJSONRequestBody{AccountIds: []openapitypes.UUID{recipient}})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, forbidden.StatusCode(), string(forbidden.Body))
}

func recipientIDs(recipients []*cinemaregevents.RecommendationRecipient) []string {
	ids := make([]string, 0, len(recipients))
	for _, recipient := range recipients {
		ids = append(ids, recipient.GetAccountID())
	}
	return ids
}

func recipientEmails(recipients []*cinemaregevents.RecommendationRecipient) []string {
	emails := make([]string, 0, len(recipients))
	for _, recipient := range recipients {
		emails = append(emails, recipient.GetEmail())
	}
	return emails
}
