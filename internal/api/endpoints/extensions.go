package endpoints

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/tajchert/suuntool/internal/api"
)

// DefaultExtensionTypes mirrors the set sent by the Android app.
var DefaultExtensionTypes = []string{
	"SummaryExtension", "FitnessExtension", "SkiExtension",
	"IntensityExtension", "DiveHeaderExtension",
	"SwimmingHeaderExtension", "WeatherExtension", "JumpRopeExtension",
}

// FetchExtensions hits POST /v1/workout/extensions/{key} with a JSON body listing
// the extension types the caller wants. Despite the POST verb this is a read —
// the server filters down to whatever the workout actually has.
//
// Returns the raw payload (server shape varies per workout/extension mix).
func FetchExtensions(ctx context.Context, c *api.Client, workoutKey string, types []string) (json.RawMessage, error) {
	if len(types) == 0 {
		types = DefaultExtensionTypes
	}
	body, hdr, err := api.JSONBody(types)
	if err != nil {
		return nil, &api.Error{Code: "USAGE", Message: "marshal types: " + err.Error(), Exit: 2}
	}
	resp, err := c.Do(ctx, "POST", "workout/extensions/"+workoutKey, body, hdr)
	if err != nil {
		return nil, annotateExtensionsError(err)
	}
	return api.DecodeAsko[json.RawMessage](resp)
}

// annotateExtensionsError attaches a hint to the opaque 500 this endpoint
// returns for some workouts.
//
// The request suuntool sends is byte-identical to the Android app's — same POST,
// same singular /workout/extensions/{key} path, same bare JSON array body. The
// difference is when it is sent: the app reaches this endpoint through
// fetchExtensionsIfNeeded, gated on a workout-header predicate, rather than
// calling it for every workout. So a 500 here is not a malformed request, and
// retrying it unchanged will not help — the workout most likely carries no
// extension data of the requested types.
//
// There is nothing structural to fix on our side, so say that plainly instead
// of leaving the caller to re-derive it.
func annotateExtensionsError(err error) error {
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.HTTP < 500 {
		return err
	}
	if apiErr.Hint != "" {
		return err
	}
	annotated := *apiErr
	annotated.Hint = "Suunto returns 500 here for workouts with no extension data of the requested types. " +
		"The request itself is well-formed, so retrying it unchanged won't help — narrow --types, " +
		"or check whether the workout has extensions at all via 'workouts get <key>'."
	return &annotated
}
