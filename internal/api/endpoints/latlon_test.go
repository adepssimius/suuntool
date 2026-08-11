package endpoints_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tajchert/suuntool/internal/api"
	"github.com/tajchert/suuntool/internal/api/endpoints"
)

// Positions arrive as {x, y} — x is the longitude, y the latitude. Decoding
// into latitude/longitude tags matched nothing, so every position had silently
// been {0, 0}. Coordinates below are synthetic.
func TestLatLon_DecodesFromXY(t *testing.T) {
	var p endpoints.LatLon
	require.NoError(t, json.Unmarshal([]byte(`{"x":-20.25,"y":10.5}`), &p))
	assert.Equal(t, 10.5, p.Latitude, "y is the latitude")
	assert.Equal(t, -20.25, p.Longitude, "x is the longitude")
	assert.Equal(t, -20.25, p.X)
	assert.Equal(t, 10.5, p.Y)
}

func TestLatLon_AcceptsExplicitLatitudeLongitude(t *testing.T) {
	var p endpoints.LatLon
	require.NoError(t, json.Unmarshal([]byte(`{"latitude":10.5,"longitude":-20.25}`), &p))
	assert.Equal(t, 10.5, p.Latitude)
	assert.Equal(t, -20.25, p.Longitude)
}

func TestLatLon_RejectsMalformedJSON(t *testing.T) {
	var p endpoints.LatLon
	require.Error(t, json.Unmarshal([]byte(`{"x":}`), &p))
}

// End to end: a workout's three position fields all decode.
func TestGetWorkout_PositionsDecodeFromXY(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":{
			"key":"wk1",
			"startPosition":{"x":-20.25,"y":10.5},
			"stopPosition":{"x":-20.26,"y":10.6},
			"centerPosition":{"x":-20.255,"y":10.55}
		}}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	w, err := endpoints.GetWorkout(context.Background(), client, "wk1")
	require.NoError(t, err)

	require.NotNil(t, w.StartPosition)
	assert.Equal(t, 10.5, w.StartPosition.Latitude)
	assert.Equal(t, -20.25, w.StartPosition.Longitude)
	require.NotNil(t, w.StopPosition)
	assert.Equal(t, 10.6, w.StopPosition.Latitude)
	require.NotNil(t, w.CenterPosition)
	assert.Equal(t, 10.55, w.CenterPosition.Latitude)
	assert.Equal(t, -20.255, w.CenterPosition.Longitude)
}
