package realtime

import (
	"testing"

	"github.com/google/uuid"
)

func TestDecodeEventRejectsOtherConversation(t *testing.T) {
	workspace := uuid.New()
	conversation := uuid.New()
	event := Event{ID: uuid.New(), Type: "message.created", WorkspaceID: workspace, ConversationID: conversation}
	data, err := Encode(event)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := decodeEvent(string(data), workspace, conversation); !ok {
		t.Fatal("expected matching event")
	}
	if _, ok := decodeEvent(string(data), workspace, uuid.New()); ok {
		t.Fatal("accepted another conversation")
	}
	if _, ok := decodeEvent(string(data), uuid.New(), conversation); ok {
		t.Fatal("accepted another workspace")
	}
}

func TestDecodeEventRejectsMalformedAndMissingIdentity(t *testing.T) {
	workspace, conversation := uuid.New(), uuid.New()
	if _, ok := decodeEvent("{", workspace, conversation); ok {
		t.Fatal("accepted malformed event")
	}
	data, err := Encode(Event{WorkspaceID: workspace, ConversationID: conversation})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := decodeEvent(string(data), workspace, conversation); ok {
		t.Fatal("accepted event without identity")
	}
}
