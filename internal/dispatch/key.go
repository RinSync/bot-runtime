package dispatch

import "errors"

type DeliveryKey struct { Origin string; EventID string }

// Key scopes deduplication to the issuing authority. Persistence is required
// before any delivery is acknowledged; this is not a durable queue.
func Key(origin, eventID string) (DeliveryKey, error) {
 if origin == "" || eventID == "" { return DeliveryKey{}, errors.New("missing delivery identity") }
 return DeliveryKey{Origin:origin, EventID:eventID}, nil
}
