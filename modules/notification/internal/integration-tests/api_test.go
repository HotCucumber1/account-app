package integration_tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
	"github.com/stretchr/testify/require"

	domainevent "github.com/distributed-programming-2026/lib/event"

	cinemaregevents "cinemareg/api/events"
)

const (
	ownerName        = "Владелец"
	recipientEmail   = "recipient@example.com"
	movieTitle       = "Матрица"
	movieOrigTitle   = "The Matrix"
	movieYear        = 1999
	movieGenres      = "фантастика, боевик"
	movieDescription = "Хакер Нео узнаёт, что мир — симуляция."
	moviePosterURL   = "https://image.tmdb.org/t/p/w500/p.jpg"
)

func TestMovieRecommendedEmail(t *testing.T) {
	connection := amqp.NewConnection("notification-integration-test", amqp.ConnectionConfig{
		URL:            env.AMQPURL(),
		ConnectTimeout: 5 * time.Second,
	}, logging.New(logging.Config{AppID: "notification-integration-test"}))
	t.Cleanup(func() { _ = connection.Stop() })
	transport, err := eventamqp.NewDispatcher(connection.Producer(domainevent.DomainExchange(), nil, nil))
	require.NoError(t, err)
	dispatcher := domainevent.NewDispatcherProxy(t.Context(), "cinemareg", transport)
	err = connection.Start()
	require.NoError(t, err)

	err = dispatcher.Dispatch(&cinemaregevents.MovieRecommended{
		OwnerName: ownerName,
		Movie: &cinemaregevents.MovieSummary{
			Title:         movieTitle,
			OriginalTitle: movieOrigTitle,
			Year:          movieYear,
			Genres:        []string{"фантастика", "боевик"},
			Description:   movieDescription,
			PosterURL:     moviePosterURL,
		},
		Recipients: []*cinemaregevents.RecommendationRecipient{
			{AccountID: "01900000-0000-7000-8000-000000000001", Email: recipientEmail},
		},
	})
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return loadNotifications(t).delivered(recipientEmail)
	}, 30*time.Second, 200*time.Millisecond)

	rows := loadNotifications(t)
	var found *notificationRow
	for index, row := range rows {
		if row.Recipient == recipientEmail {
			found = &rows[index]
			break
		}
	}
	require.NotNil(t, found, "уведомление для %s не найдено", recipientEmail)
	require.Equal(t, "sent", found.Status, "отправка не удалась: %s", found.Failure)
	require.Contains(t, found.Subject, ownerName)
	require.Contains(t, found.Subject, movieTitle)

	messages, err := mailpitMessages(t)
	require.NoError(t, err)
	var letter *mailpitMessage
	for index, message := range messages {
		if message.sentTo(recipientEmail) {
			letter = &messages[index]
			break
		}
	}
	require.NotNil(t, letter, "письмо с рекомендацией не найдено в mailpit")
	require.Contains(t, letter.Subject, movieTitle)
}

type notificationRow struct {
	Recipient string `db:"recipient"`
	Subject   string `db:"subject"`
	Status    string `db:"status"`
	Failure   string `db:"failure"`
}

type notificationRows []notificationRow

func (rows notificationRows) delivered(recipient string) bool {
	for _, row := range rows {
		if row.Recipient == recipient && row.Status == "sent" {
			return true
		}
	}
	return false
}

func loadNotifications(t *testing.T) notificationRows {
	t.Helper()
	var rows []notificationRow
	err := env.App("notification").DB.SelectContext(t.Context(), "test.notifications", &rows,
		"SELECT recipient, subject, status, failure FROM notification")
	require.NoError(t, err)
	return rows
}

func mailpitMessages(t *testing.T) ([]mailpitMessage, error) {
	t.Helper()
	address, err := env.ContainerAddress(t.Context(), "mailpit", "8025/tcp")
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("http://%s/api/v1/messages?limit=100", address), http.NoBody)
	if err != nil {
		return nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mailpit returned status %d", response.StatusCode)
	}
	var parsed mailpitResponse
	err = json.NewDecoder(response.Body).Decode(&parsed)
	if err != nil {
		return nil, err
	}
	return parsed.Messages, nil
}

type mailpitMessage struct {
	To []struct {
		Address string `json:"Address"`
	} `json:"To"`
	Subject string `json:"Subject"`
}

type mailpitResponse struct {
	Messages []mailpitMessage `json:"messages"`
}

func (m mailpitMessage) sentTo(email string) bool {
	for _, to := range m.To {
		if to.Address == email {
			return true
		}
	}
	return false
}
