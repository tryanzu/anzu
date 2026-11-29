package realtime

import (
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// chatSafeFields lists the only params a chat message may carry to listeners.
var chatSafeFields = [...]string{"id", "msg", "userId", "from", "avatar", "at"}

// safeChatParams is the outbound field selection for chat messages. It copies
// only the allowlisted fields and only when their value is a scalar, so a
// stored or client-supplied record with extra or nested data cannot leak it.
func safeChatParams(params map[string]interface{}) map[string]interface{} {
	safe := make(map[string]interface{}, len(chatSafeFields))
	for _, key := range chatSafeFields {
		v, ok := params[key]
		if !ok {
			continue
		}
		switch v.(type) {
		case nil, string, primitive.ObjectID, time.Time:
			safe[key] = v
		}
	}
	return safe
}

// safeChatContent decodes an encoded chat envelope and re-encodes it with its
// params passed through safeChatParams. It reports false when the envelope
// cannot be decoded, in which case nothing must be written.
func safeChatContent(content string) (string, bool) {
	var ev SocketEvent
	if err := json.Unmarshal([]byte(content), &ev); err != nil || ev.Event == "" {
		return "", false
	}
	ev.Params = safeChatParams(ev.Params)
	return ev.encode(), true
}
