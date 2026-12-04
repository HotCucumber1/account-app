package integration_tests

import (
	"net/http"
	"testing"
	"time"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"

	explorerevents "explorer/api/events"
	explorerinternalapi "explorer/api/server/internalapi"
	"explorer/api/server/publicapi"
)

const (
	moscowLatitude  = 55.752220
	moscowLongitude = 37.615560
	exploreRadius   = 20.0
)

func trackPoint(latitude, longitude float64) publicapi.TrackPoint {
	return trackPointAt(latitude, longitude, time.Now().UTC())
}

func trackPointAt(latitude, longitude float64, timestamp time.Time) publicapi.TrackPoint {
	return publicapi.TrackPoint{
		Latitude:      latitude,
		Longitude:     longitude,
		Timestamp:     timestamp,
		ExploreRadius: exploreRadius,
	}
}

func accountID() openapitypes.UUID {
	return openapitypes.UUID(uuid.NewV7())
}

func TestTrackLifecycle(t *testing.T) {
	client := publicClient(t)
	account := accountID()

	track := createTrack(t, client, account)
	require.Equal(t, publicapi.Active, track.Status)
	require.Equal(t, 0.0, track.DistanceMeters)
	require.Equal(t, 0, track.PointCount)
	require.Nil(t, track.EndedAt)
	require.False(t, track.CreatedAt.IsZero())

	envelope, created := requireEvent(t, "TrackCreated", func(e *explorerevents.TrackCreated) bool {
		return e.TrackID == track.Id.String()
	})
	require.Equal(t, account.String(), created.AccountID)
	require.Equal(t, "explorer", envelope.Producer())

	base := time.Now().UTC().Add(-time.Minute)
	first := trackPointAt(moscowLatitude, moscowLongitude, base)
	second := trackPointAt(moscowLatitude+0.00005, moscowLongitude, base.Add(10*time.Second))
	result := recordPoints(t, client, account, track.Id, first, second)
	require.Equal(t, 2, result.Recorded)
	require.Greater(t, result.CellsExplored, 0)
	exploredFirstBatch := result.CellsExplored

	requireEvent(t, "PointsRecorded", func(e *explorerevents.PointsRecorded) bool {
		return e.TrackID == track.Id.String() && e.Count == 2
	})

	repeat := recordPoints(t, client, account, track.Id, trackPointAt(moscowLatitude+0.00005, moscowLongitude, base.Add(20*time.Second)))
	require.Equal(t, 1, repeat.Recorded)
	require.Zero(t, repeat.CellsExplored)

	completed, err := client.CompleteTrackWithResponse(t.Context(), track.Id, &publicapi.CompleteTrackParams{XAccountID: account},
		publicapi.CompleteTrackJSONRequestBody{EndedAt: time.Now().UTC()})
	require.NoError(t, err)
	require.Equal(t, 200, completed.StatusCode(), string(completed.Body))
	require.Equal(t, publicapi.Completed, completed.JSON200.Status)
	require.NotNil(t, completed.JSON200.EndedAt)
	require.Greater(t, completed.JSON200.DistanceMeters, 0.0)
	require.Equal(t, 3, completed.JSON200.PointCount)

	requireEvent(t, "TrackCompleted", func(e *explorerevents.TrackCompleted) bool {
		return e.TrackID == track.Id.String() && e.PointCount == 3
	})
	requireEvent(t, "CellsExplored", func(e *explorerevents.CellsExplored) bool {
		return e.AccountID == account.String() && int(e.Count) == exploredFirstBatch
	})

	list, err := client.ListTracksWithResponse(t.Context(), &publicapi.ListTracksParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, list.StatusCode(), string(list.Body))
	require.Equal(t, 1, list.JSON200.Total)
	require.Len(t, list.JSON200.Items, 1)
	require.Equal(t, publicapi.Completed, list.JSON200.Items[0].Status)

	byStatus, err := client.ListTracksWithResponse(t.Context(), &publicapi.ListTracksParams{
		XAccountID: account,
		Status:     statusPointer(publicapi.Active),
	})
	require.NoError(t, err)
	require.Zero(t, byStatus.JSON200.Total)

	fetched, err := client.GetTrackWithResponse(t.Context(), track.Id, &publicapi.GetTrackParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, fetched.StatusCode())
	require.Equal(t, publicapi.Completed, fetched.JSON200.Status)

	points, err := client.ListPointsWithResponse(t.Context(), track.Id, &publicapi.ListPointsParams{XAccountID: account})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, points.StatusCode(), string(points.Body))
	require.Len(t, points.JSON200.Items, 3)
	require.Equal(t, second.Latitude, points.JSON200.Items[1].Latitude)

	after := points.JSON200.Items[0].Timestamp
	cursor, err := client.ListPointsWithResponse(t.Context(), track.Id, &publicapi.ListPointsParams{
		XAccountID: account,
		After:      &after,
	})
	require.NoError(t, err)
	require.Len(t, cursor.JSON200.Items, 2)

	rejected, err := client.RecordPointsWithResponse(t.Context(), track.Id, &publicapi.RecordPointsParams{XAccountID: account},
		publicapi.RecordPointsJSONRequestBody{Points: []publicapi.TrackPoint{trackPoint(moscowLatitude, moscowLongitude)}})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rejected.StatusCode())
	require.Equal(t, "invalid_request", rejected.JSON400.Code)

	info, err := grpcClient(t).GetTrack(t.Context(), &explorerinternalapi.GetTrackRequest{
		TrackID:   track.Id.String(),
		AccountID: account.String(),
	})
	require.NoError(t, err)
	require.Equal(t, "completed", info.Status)
	require.Equal(t, 3, int(info.PointCount))
	require.InDelta(t, completed.JSON200.DistanceMeters, info.DistanceMeters, 0.001)

	_, err = grpcClient(t).GetTrack(t.Context(), &explorerinternalapi.GetTrackRequest{
		TrackID:   track.Id.String(),
		AccountID: accountID().String(),
	})
	require.Equal(t, codes.NotFound, grpcCode(err))
}

func TestTrackIsolationAndValidation(t *testing.T) {
	client := publicClient(t)
	account := accountID()
	track := createTrack(t, client, account)

	other := accountID()
	foreign, err := client.GetTrackWithResponse(t.Context(), track.Id, &publicapi.GetTrackParams{XAccountID: other})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, foreign.StatusCode())
	require.Equal(t, "track_not_found", foreign.JSON404.Code)

	invalidCoordinate := trackPoint(91.0, moscowLongitude)
	invalid, err := client.RecordPointsWithResponse(t.Context(), track.Id, &publicapi.RecordPointsParams{XAccountID: account},
		publicapi.RecordPointsJSONRequestBody{Points: []publicapi.TrackPoint{invalidCoordinate}})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalid.StatusCode())

	invalidRadius := trackPoint(moscowLatitude, moscowLongitude)
	invalidRadius.ExploreRadius = 0
	invalidRadiusResponse, err := client.RecordPointsWithResponse(t.Context(), track.Id, &publicapi.RecordPointsParams{XAccountID: account},
		publicapi.RecordPointsJSONRequestBody{Points: []publicapi.TrackPoint{invalidRadius}})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, invalidRadiusResponse.StatusCode())

	empty, err := client.RecordPointsWithResponse(t.Context(), track.Id, &publicapi.RecordPointsParams{XAccountID: account},
		publicapi.RecordPointsJSONRequestBody{Points: []publicapi.TrackPoint{}})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, empty.StatusCode())

	anonymous, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
		"http://"+testEnv.conf.HTTP.Address+"/api/public/v1/tracks", http.NoBody)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(anonymous)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusBadRequest, response.StatusCode)

	missing, err := client.CompleteTrackWithResponse(t.Context(), publicapi.TrackID(uuid.NewV7()), &publicapi.CompleteTrackParams{XAccountID: account},
		publicapi.CompleteTrackJSONRequestBody{EndedAt: time.Now().UTC()})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, missing.StatusCode())
	require.Equal(t, "track_not_found", missing.JSON404.Code)
}

func TestStatsAndLeaderboard(t *testing.T) {
	client := publicClient(t)
	leader := accountID()
	follower := accountID()

	leaderTrack := createTrack(t, client, leader)
	leaderPoints := []publicapi.TrackPoint{
		trackPoint(moscowLatitude, moscowLongitude),
		trackPoint(moscowLatitude+0.0001, moscowLongitude),
	}
	for index := range leaderPoints {
		leaderPoints[index].ExploreRadius = 50
	}
	recordPoints(t, client, leader, leaderTrack.Id, leaderPoints...)
	_, err := client.CompleteTrackWithResponse(t.Context(), leaderTrack.Id, &publicapi.CompleteTrackParams{XAccountID: leader},
		publicapi.CompleteTrackJSONRequestBody{EndedAt: time.Now().UTC()})
	require.NoError(t, err)

	followerTrack := createTrack(t, client, follower)
	followerPoint := trackPoint(moscowLatitude, moscowLongitude)
	followerPoint.ExploreRadius = 10
	recordPoints(t, client, follower, followerTrack.Id, followerPoint)

	leaderStats, err := client.GetMyStatsWithResponse(t.Context(), &publicapi.GetMyStatsParams{XAccountID: leader})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, leaderStats.StatusCode(), string(leaderStats.Body))
	require.Equal(t, 1, leaderStats.JSON200.TrackCount)
	require.Equal(t, 1, leaderStats.JSON200.CompletedTrackCount)
	require.Greater(t, leaderStats.JSON200.TotalDistanceMeters, 0.0)
	require.Greater(t, leaderStats.JSON200.ExploredCellCount, 0)
	require.Greater(t, leaderStats.JSON200.TotalAreaSquareMeters, 0.0)

	followerStats, err := client.GetMyStatsWithResponse(t.Context(), &publicapi.GetMyStatsParams{XAccountID: follower})
	require.NoError(t, err)
	require.Greater(t, followerStats.JSON200.ExploredCellCount, 0)
	require.Less(t, followerStats.JSON200.ExploredCellCount, leaderStats.JSON200.ExploredCellCount)

	overview, err := client.GetOverviewStatsWithResponse(t.Context(), &publicapi.GetOverviewStatsParams{XAccountID: leader})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, overview.StatusCode(), string(overview.Body))
	require.GreaterOrEqual(t, overview.JSON200.UserCount, 2)
	require.GreaterOrEqual(t, overview.JSON200.TrackCount, 2)
	require.Greater(t, overview.JSON200.TotalAreaSquareMeters, 0.0)

	leaderboard, err := client.GetLeaderboardWithResponse(t.Context(), &publicapi.GetLeaderboardParams{
		XAccountID: leader,
		Limit:      intPointer(100),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, leaderboard.StatusCode(), string(leaderboard.Body))

	var leaderEntry, followerEntry *publicapi.LeaderboardEntry
	for index := range leaderboard.JSON200.Items {
		switch leaderboard.JSON200.Items[index].AccountId {
		case leader:
			leaderEntry = &leaderboard.JSON200.Items[index]
		case follower:
			followerEntry = &leaderboard.JSON200.Items[index]
		}
	}
	require.NotNil(t, leaderEntry, "leader must be present in the leaderboard")
	require.NotNil(t, followerEntry, "follower must be present in the leaderboard")
	require.Less(t, leaderEntry.Rank, followerEntry.Rank)
	require.Equal(t, leaderStats.JSON200.TrackCount, leaderEntry.TrackCount)
	require.Equal(t, leaderStats.JSON200.ExploredCellCount, leaderEntry.ExploredCellCount)
	require.InDelta(t, leaderStats.JSON200.TotalAreaSquareMeters, leaderEntry.TotalAreaSquareMeters, 0.001)
	require.InDelta(t, leaderStats.JSON200.TotalDistanceMeters, leaderEntry.TotalDistanceMeters, 0.001)
}

func TestMessageHandlerConsumesEvents(t *testing.T) {
	client := publicClient(t)
	account := accountID()

	track := createTrack(t, client, account)
	recordPoints(t, client, account, track.Id, trackPoint(moscowLatitude, moscowLongitude))

	waitForEventLog(t, "track created", "track_id", track.Id.String(), 1)
	waitForEventLog(t, "points recorded", "track_id", track.Id.String(), 1)

	var markers int
	require.Eventually(t, func() bool {
		err := testEnv.connector.TransactionalClient().GetContext(t.Context(), "test.inbox", &markers,
			"SELECT COUNT(*) FROM event_inbox WHERE consumer = ? AND event_type = 'TrackCreated'",
			testEnv.conf.AMQP.Queue)
		return err == nil && markers >= 1
	}, 30*time.Second, 20*time.Millisecond)
}
