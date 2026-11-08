package ws

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/coder/websocket"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	gatewayv1 "github.com/parity/parity/gen/go/parity/gateway/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type fakeSignalStream struct {
	msgs []*callsv1.SignalStreamResponse
	i    int
}

func (s *fakeSignalStream) Recv() (*callsv1.SignalStreamResponse, error) {
	if s.i >= len(s.msgs) {
		return nil, io.EOF
	}
	m := s.msgs[s.i]
	s.i++
	return m, nil
}

type captureWS struct {
	writes [][]byte
}

func (c *captureWS) Write(ctx context.Context, typ websocket.MessageType, data []byte) error {
	c.writes = append(c.writes, append([]byte(nil), data...))
	return nil
}

func TestPumpStreamToWSForwardsCallControl(t *testing.T) {
	body := &callsv1.CallControlPayload{}
	body.Msg = &callsv1.CallControlPayload_CallEnded{
		CallEnded: &callsv1.ServerCallEnded{},
	}
	stream := &fakeSignalStream{
		msgs: []*callsv1.SignalStreamResponse{
			{Control: body},
		},
	}
	var conn captureWS
	h := &Handler{}
	if err := h.pumpStreamToWS(context.Background(), stream, &conn); !errors.Is(err, io.EOF) {
		t.Fatalf("want EOF after stream ends, got %v", err)
	}
	if len(conn.writes) != 1 {
		t.Fatalf("writes: %d", len(conn.writes))
	}
	var env gatewayv1.Envelope
	if err := protojson.Unmarshal(conn.writes[0], &env); err != nil {
		t.Fatal(err)
	}
	if env.GetType() != gatewayv1.Type_TYPE_CALL_CONTROL {
		t.Fatalf("want TYPE_CALL_CONTROL, got %v", env.GetType())
	}
	var cc callsv1.CallControlPayload
	if err := proto.Unmarshal(env.GetPayload(), &cc); err != nil {
		t.Fatal(err)
	}
	if cc.GetCallEnded() == nil {
		t.Fatal("expected call_ended in payload")
	}
}
