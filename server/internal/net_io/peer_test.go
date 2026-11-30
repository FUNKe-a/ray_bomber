package netio

import (
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

func TestSlowPeerDoesNotBlockHealthyPeer(t *testing.T) {
	slowServer, slowClient := net.Pipe()
	fastServer, fastClient := net.Pipe()

	slow := newPeer(slowServer)
	fast := newPeer(fastServer)

	t.Cleanup(func() {
		slow.stop()
		fast.stop()
		_ = slowClient.Close()
		_ = fastClient.Close()
	})

	go slow.writeLoop()
	go fast.writeLoop()

	recipients := []net.Conn{slow, fast}
	message := &protocol.Envelope{
		Payload: &protocol.Envelope_GameStart{
			GameStart: &protocol.GameStart{RoundId: 1},
		},
	}

	// Nobody reads slowClient. Put it first in broadcast order.
	if err := BroadcastMessage(slices.Values(recipients), message); err != nil {
		t.Fatal(err)
	}

	// Reuse the protobuf to verify each enqueue captured its own bytes.
	message.GetGameStart().RoundId = 2
	if err := SendMessage(fast, message); err != nil {
		t.Fatal(err)
	}

	if err := fastClient.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	for _, want := range []uint64{1, 2} {
		var received protocol.Envelope
		if err := GetMessage(fastClient, &received); err != nil {
			t.Fatal(err)
		}
		if got := received.GetGameStart().GetRoundId(); got != want {
			t.Fatalf("round ID = %d, want %d", got, want)
		}
	}

	// At most one packet is in flight in addition to the buffered ones.
	var sendErr error
	for i := 0; i < outboundQueueSize+2; i++ {
		sendErr = SendMessage(slow, message)
		if sendErr != nil {
			break
		}
	}
	if !errors.Is(sendErr, errOutboundQueueFull) {
		t.Fatalf("slow peer error = %v, want queue overflow", sendErr)
	}

	// The healthy peer still works after the slow peer has been stopped.
	message.GetGameStart().RoundId = 3
	if err := SendMessage(fast, message); err != nil {
		t.Fatal(err)
	}

	var received protocol.Envelope
	if err := GetMessage(fastClient, &received); err != nil {
		t.Fatal(err)
	}
	if got := received.GetGameStart().GetRoundId(); got != 3 {
		t.Fatalf("round ID = %d, want 3", got)
	}
}
