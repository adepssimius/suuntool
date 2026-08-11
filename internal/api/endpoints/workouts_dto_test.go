package endpoints_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tajchert/suuntool/internal/api"
	"github.com/tajchert/suuntool/internal/api/endpoints"
)

// fullWorkoutJSON is one workout carrying every key the server is known to
// return, with a non-zero value for each. Non-zero matters: the coverage test
// below re-marshals the decoded struct and compares key sets, so a zero value
// on an omitempty field would look identical to a dropped field.
const fullWorkoutJSON = `{
  "key": "wk1",
  "workoutKey": "wk1",
  "username": "alice",
  "activityId": 1,
  "startTime": 1700000000000,
  "stopTime": 1700003600000,
  "created": 1700000100000,
  "lastModified": 1700000200000,
  "timeOffsetInMinutes": -300,
  "totalTime": 3600.0,
  "totalDistance": 10000.0,
  "totalAscent": 250.0,
  "totalDescent": 240.0,
  "maxAltitude": 812.5,
  "minAltitude": 120.25,
  "estimatedFloorsClimbed": 12.0,
  "maxSpeed": 4.5,
  "avgSpeed": 2.78,
  "avgPace": 360.0,
  "avgPower": 210.0,
  "stepCount": 8400,
  "energyConsumption": 750.0,
  "recoveryTime": 43200,
  "cumulativeRecoveryTime": 86400,
  "timeInZone0": 100.0,
  "timeInZone1": 200.0,
  "timeInZone2": 300.0,
  "timeInZone3": 400.0,
  "timeInZone4": 500.0,
  "timeInZone5": 600.0,
  "description": "long loop with a friend",
  "userTags": ["t1", "t2"],
  "userTagData": [
    {"id": "t1", "name": "hiking", "lastAddedDate": 1700000000000, "lastModifiedDate": 1700000000000},
    {"id": "t2", "name": "with-company", "lastAddedDate": 1700000000000, "lastModifiedDate": 1700000000000}
  ],
  "suuntoTags": ["TRAIL"],
  "achievements": ["LONGEST_HIKE"],
  "photos": [{"key":"p1","workoutKey":"wk1","username":"alice","description":"summit","url":"https://example.com/p1.jpg","width":1200,"height":900,"timestamp":1700000000000,"totalTime":1800.0,"coverImage":true,"contentReviewStatus":1,"location":null}],
  "comments": [{"key":"c1","comment":"nice one","username":"bob","timestamp":1700000000000,"realname":"Bob","profilePictureUrl":null}],
  "reactions": [{"utfCode":"1f44d","count":2,"userReacted":true}],
  "commentCount": 3,
  "reactionCount": 4,
  "pictureCount": 5,
  "viewCount": 6,
  "sharingFlags": 7,
  "visibilityExplore": true,
  "visibilityFriends": true,
  "visibilityGroups": true,
  "visibilityFacebook": true,
  "visibilityTwitter": true,
  "isManuallyAdded": true,
  "hrdata": {"max": 180.0, "avg": 150.0},
  "tss": {"trainingStressScore": 80.0},
  "tssList": [{"trainingStressScore": 80.0}],
  "startPosition": {"x": -20.25, "y": 10.5},
  "stopPosition": {"x": -20.26, "y": 10.6},
  "centerPosition": {"x": -20.255, "y": 10.55},
  "polyline": "abc123",
  "cadence": {"avg": 82.0, "max": 94.0},
  "rankings": {"totalTimeOnRouteRanking": {"originalRanking": 3, "originalNumberOfWorkouts": 11}},
  "zoneSense": {
    "aerobicBaseline": 0.6,
    "cumulativeBaseline": 0.8,
    "zones": {
      "aerobicThreshold": {"bmp": 138.5},
      "anaerobicThreshold": {"bmp": 179.0},
      "timeInAerobicZoneMs": 1200000,
      "timeInAnaerobicZoneMs": 300000,
      "timeInVo2MaxZoneMs": 60000
    }
  },
  "extensions": [{"type": "SummaryExtension"}]
}`

func workoutServer(t *testing.T, payload string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":` + payload + `}`))
	}))
}

func jsonKeys(t *testing.T, b []byte) []string {
	t.Helper()
	var m map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(b, &m))
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestGetWorkout_CoversEveryServerKey is the guard against the failure mode
// that motivated the complete DTO: encoding/json drops any key without a
// matching struct tag and reports nothing. Re-marshalling the decoded struct
// and diffing key sets turns that silent loss into a test failure the next
// time the server grows a field.
func TestGetWorkout_CoversEveryServerKey(t *testing.T) {
	srv := workoutServer(t, fullWorkoutJSON)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)
	require.NotNil(t, w)

	roundTripped, err := json.Marshal(w)
	require.NoError(t, err)

	got := map[string]bool{}
	for _, k := range jsonKeys(t, roundTripped) {
		got[k] = true
	}

	var missing []string
	for _, k := range jsonKeys(t, []byte(fullWorkoutJSON)) {
		if !got[k] {
			missing = append(missing, k)
		}
	}
	assert.Empty(t, missing, "server keys silently dropped by RemoteSyncedWorkout; add a struct tag for each")
}

func TestGetWorkout_DecodesAnnotationFields(t *testing.T) {
	srv := workoutServer(t, fullWorkoutJSON)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)

	assert.Equal(t, "long loop with a friend", w.Description)
	assert.Equal(t, []endpoints.TagID{"t1", "t2"}, w.UserTags)
	require.Len(t, w.UserTagData, 2)
	assert.Equal(t, "hiking", w.UserTagData[0].Name)
	assert.Equal(t, []string{"TRAIL"}, w.SuuntoTags)
	assert.Equal(t, []string{"hiking", "with-company"}, w.Tags())
	assert.Equal(t, 3, w.CommentCount)
	assert.Equal(t, 7, w.SharingFlags)
	assert.True(t, w.IsManuallyAdded)
	require.NotNil(t, w.TimeInZone3)
	assert.Equal(t, 400.0, *w.TimeInZone3)
	require.NotNil(t, w.VisibilityExplore)
	assert.True(t, *w.VisibilityExplore)
}

// TestListWorkouts_CarriesUserTagData pins the placement decision: userTagData
// (tag names resolved inline) is returned by the list endpoint, so it lives on
// the base type rather than the detail type.
func TestListWorkouts_CarriesUserTagData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":[` + fullWorkoutJSON + `],"metadata":{"until":1700001000000}}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	list, err := endpoints.ListWorkouts(context.Background(), client, endpoints.ListWorkoutsOpts{})
	require.NoError(t, err)
	require.Len(t, list.Items, 1)

	assert.Equal(t, "long loop with a friend", list.Items[0].Description)
	require.Len(t, list.Items[0].UserTagData, 2)
	assert.Equal(t, "with-company", list.Items[0].UserTagData[1].Name)
	assert.Equal(t, int64(1700001000000), list.Until)
}

// TestGetWorkout_ToleratesFieldTypeMismatch covers the decode contract for the
// fields whose wire type is still unconfirmed: a wrong guess must cost that one
// field, not the whole read.
func TestGetWorkout_ToleratesFieldTypeMismatch(t *testing.T) {
	srv := workoutServer(t, `{"key":"wk1","description":"kept","sharingFlags":"not-an-int","commentCount":9}`)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)
	assert.Equal(t, "wk1", w.Key)
	assert.Equal(t, "kept", w.Description)
	assert.Equal(t, 0, w.SharingFlags, "mismatched field falls back to zero")
	assert.Equal(t, 9, w.CommentCount, "fields after the mismatch still decode")
}

func TestGetWorkout_RejectsMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":{"key":"wk1",]}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	_, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.Error(t, err)
}

// TestTagID_AcceptsStringOrNumber covers the unpinned tag-id wire type.
func TestTagID_AcceptsStringOrNumber(t *testing.T) {
	var got struct {
		Tags []endpoints.TagID `json:"userTags"`
	}
	require.NoError(t, json.Unmarshal([]byte(`{"userTags":["abc",42,null]}`), &got))
	assert.Equal(t, []endpoints.TagID{"abc", "42", ""}, got.Tags)
}

func TestGetWorkoutRaw_ReturnsPayloadVerbatim(t *testing.T) {
	srv := workoutServer(t, fullWorkoutJSON)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	raw, err := endpoints.GetWorkoutRaw(context.Background(), client, "wk1")
	require.NoError(t, err)

	assert.Equal(t, jsonKeys(t, []byte(fullWorkoutJSON)), jsonKeys(t, raw))
}

func TestWorkoutDetailPretty_ShowsDescriptionAndTags(t *testing.T) {
	srv := workoutServer(t, fullWorkoutJSON)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)

	out := w.Pretty()
	assert.Contains(t, out, "long loop with a friend")
	assert.Contains(t, out, "hiking, with-company")
	assert.Contains(t, out, "TRAIL")
}

// zoneSense thresholds are objects, not bare numbers. Typing them as float64
// cost the value silently, since the decoder tolerates type mismatches.
func TestGetWorkout_DecodesZoneSenseThresholds(t *testing.T) {
	srv := workoutServer(t, fullWorkoutJSON)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)

	require.NotNil(t, w.ZoneSense)
	require.NotNil(t, w.ZoneSense.Zones)
	require.NotNil(t, w.ZoneSense.Zones.AerobicThreshold)
	require.NotNil(t, w.ZoneSense.Zones.AerobicThreshold.Bmp)
	assert.Equal(t, 138.5, *w.ZoneSense.Zones.AerobicThreshold.Bmp)
	require.NotNil(t, w.ZoneSense.Zones.TimeInAerobicZoneMs)
	assert.Equal(t, int64(1200000), *w.ZoneSense.Zones.TimeInAerobicZoneMs)
}

func TestGetWorkout_DecodesSocialContent(t *testing.T) {
	srv := workoutServer(t, fullWorkoutJSON)
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)

	require.Len(t, w.Photos, 1)
	assert.Equal(t, "summit", w.Photos[0].Description)
	assert.True(t, w.Photos[0].CoverImage)
	require.Len(t, w.Comments, 1)
	assert.Equal(t, "Bob", w.Comments[0].RealName, "inline comments carry realname")
	require.Len(t, w.Reactions, 1)
	assert.Equal(t, "1f44d", w.Reactions[0].UTFCode)
	assert.Equal(t, []string{"LONGEST_HIKE"}, w.Achievements)
	require.NotNil(t, w.Cadence)
	require.NotNil(t, w.Cadence.Max)
	assert.Equal(t, 94.0, *w.Cadence.Max)
	require.NotNil(t, w.Rankings)
	require.NotNil(t, w.Rankings.TotalTimeOnRouteRanking)
	assert.Equal(t, 3, *w.Rankings.TotalTimeOnRouteRanking.OriginalRanking)
	require.Len(t, w.UserTagData, 2)
	assert.Equal(t, int64(1700000000000), w.UserTagData[0].LastAddedDate)
}
