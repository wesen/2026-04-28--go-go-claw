package dashboard

import (
	"context"
	"time"

	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
)

// TimelineProjection is the sessionstream adapter that persists projected
// dashboard entities into the hydration store.
func TimelineProjection(ctx context.Context, ev sessionstream.Event, _ *sessionstream.Session, view sessionstream.TimelineView) ([]sessionstream.TimelineEntity, error) {
	projected, err := ProjectClawEvent(ctx, ev, view, time.Now())
	if err != nil {
		return nil, err
	}
	entities := make([]sessionstream.TimelineEntity, 0, len(projected))
	for _, upsert := range projected {
		entities = append(entities, upsert.Entity)
	}
	return entities, nil
}

// UIProjection is the sessionstream adapter that fans out entity-wrapper UI
// upserts. It intentionally delegates to ProjectClawEvent so live UI events and
// stored timeline entities are derived by the same code path.
func UIProjection(ctx context.Context, ev sessionstream.Event, _ *sessionstream.Session, view sessionstream.TimelineView) ([]sessionstream.UIEvent, error) {
	projected, err := ProjectClawEvent(ctx, ev, view, time.Now())
	if err != nil {
		return nil, err
	}
	events := make([]sessionstream.UIEvent, 0, len(projected))
	for _, upsert := range projected {
		events = append(events, upsert.UIEvent)
	}
	return events, nil
}
