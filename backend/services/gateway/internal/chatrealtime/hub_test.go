package chatrealtime

import "testing"

func TestHubNotifyNoClients(t *testing.T) {
	h := NewHub()
	h.NotifyPair("a", "b", Event{
		Type:     "chat_message",
		ThreadID: "thread-1",
		Message:  Message{ID: "m1", SenderUserID: "a", Body: "hi"},
	})
}
