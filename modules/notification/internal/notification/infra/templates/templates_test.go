package templates

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	keyOwnerName = "OwnerName"
	keyTitle     = "Title"
)

func TestRenderMovieRecommended(t *testing.T) {
	subject, body, err := Render(MovieRecommended, Data{
		keyOwnerName:    "Владелец",
		keyTitle:        "Матрица",
		"OriginalTitle": "The Matrix",
		"Year":          1999,
		"Genres":        "фантастика, боевик",
		"Description":   "Мир — симуляция.",
		"PosterURL":     "https://image.tmdb.org/t/p/w500/p.jpg",
	})
	require.NoError(t, err)
	require.Contains(t, subject, "Владелец")
	require.Contains(t, subject, "Матрица")
	require.Contains(t, body, "https://image.tmdb.org/t/p/w500/p.jpg")
	require.Contains(t, body, "The Matrix")
	require.Contains(t, body, "1999")
	require.Contains(t, body, "фантастика, боевик")
	require.Contains(t, body, "Мир — симуляция.")
}

func TestRenderMovieRecommendedWithoutOptionalFields(t *testing.T) {
	subject, body, err := Render(MovieRecommended, Data{
		keyOwnerName: "Владелец",
		keyTitle:     "Матрица",
	})
	require.NoError(t, err)
	require.Contains(t, subject, "Матрица")
	require.NotContains(t, body, "<img")
}

func TestRenderUnknownKind(t *testing.T) {
	_, _, err := Render(Kind("unknown"), Data{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknown template")
}

func TestRenderEscapesHTML(t *testing.T) {
	_, body, err := Render(MovieRecommended, Data{
		keyOwnerName: "<script>alert(1)</script>",
		keyTitle:     "Матрица & <Сёстры>",
	})
	require.NoError(t, err)
	require.NotContains(t, body, "<script>")
	require.Contains(t, body, "&lt;script&gt;")
	require.True(t, strings.Contains(body, "Матрица &amp;"))
}
