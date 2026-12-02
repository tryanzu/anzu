package realtime

import (
	"encoding/json"
	"time"
)

var featuredM chan M

func starredMessagesWorker() {
	for m := range featuredM {
		var ev SocketEvent
		err := json.Unmarshal([]byte(m.Content), &ev)
		if err != nil {
			continue
		}
		if ev.Params == nil {
			ev.Params = map[string]interface{}{}
		}
		ev.Params["at"] = time.Now()
		ev.Params = safeChatParams(ev.Params)
		m.Content = ev.encode()
		ToChan <- m
		time.Sleep(15 * time.Second)
	}
}
