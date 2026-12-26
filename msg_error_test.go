package analytics

import (
	"context"
	"errors"
	"testing"
)

func TestErrorMessage(t *testing.T) {
	err := errors.New("test error")
	msg := NewErrorMessage(err)

	if msg.ErrorText() != "test error" {
		t.Errorf("expected 'test error', got %q", msg.ErrorText())
	}

	if err := msg.Validate(); err != nil {
		t.Errorf("a message with an error should be valid, got %v", err)
	}

	if err := NewErrorMessage(nil).Validate(); err == nil {
		t.Error("a message without an error should be invalid")
	}
}

func TestQueueMessage_Error(t *testing.T) {
	previous := senders
	t.Cleanup(func() { senders = previous })
	sender := &mockSender{}
	senders = []Sender{sender}

	msg := NewErrorMessage(errors.New("test error"))
	QueueMessage(context.Background(), msg)
	QueueMessage(context.Background(), NewErrorMessage(nil))

	if len(sender.sent) != 1 || sender.sent[0] != msg {
		t.Errorf("sent %v, want only the message with an error", sender.sent)
	}
}
