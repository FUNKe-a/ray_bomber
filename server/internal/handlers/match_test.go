package handlers

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
	netio "github.com/FUNKe-a/ray_bomber/server/internal/net_io"
	"google.golang.org/protobuf/proto"
)

func TestBothPeersReceiveLivesAndResult(t *testing.T) {
	sim, err := NewRoom("")
	if err != nil {
		t.Fatal(err)
	}
	messages := make(chan netio.MsgWrapper, 4)
	connect := func(name string) (net.Conn, net.Conn) {
		t.Helper()
		server, client := net.Pipe()
		t.Cleanup(func() { client.Close() })
		client.SetDeadline(time.Now().Add(5 * time.Second))
		go netio.ServeConnection(server, messages)
		join := &protocol.Envelope{Payload: &protocol.Envelope_JoinLobbyRequest{
			JoinLobbyRequest: &protocol.JoinLobbyRequest{Username: name},
		}}
		data, err := proto.Marshal(join)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(data))), data...)); err != nil {
			t.Fatal(err)
		}
		request := <-messages
		if err := sim.handleMessage(request); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { sim.handleMessage(netio.MsgWrapper{Conn: request.Conn, Disconnected: true}) })
		return client, request.Conn
	}
	read := func(client net.Conn) *protocol.Envelope {
		t.Helper()
		msg := &protocol.Envelope{}
		if err := netio.GetMessage(client, msg); err != nil {
			t.Fatal(err)
		}
		return msg
	}

	a, first := connect("First")
	b, second := connect("Second")
	firstID := read(a).GetJoinLobbyResponse().GetId()
	secondID := read(b).GetJoinLobbyResponse().GetId()
	for _, conn := range []net.Conn{first, second} {
		if err := sim.handleMessage(netio.MsgWrapper{Conn: conn, Msg: &protocol.Envelope{
			Payload: &protocol.Envelope_UpdateReadyState{UpdateReadyState: &protocol.UpdateReadyState{IsReady: true}},
		}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := sim.handleMessage(netio.MsgWrapper{Conn: first, Msg: &protocol.Envelope{
		Payload: &protocol.Envelope_GameStartRequest{GameStartRequest: &protocol.GameStartRequest{}},
	}}); err != nil {
		t.Fatal(err)
	}
	round := sim.match.GetId()
	for _, conn := range []net.Conn{first, second} {
		if err := sim.handleMessage(netio.MsgWrapper{Conn: conn, Msg: &protocol.Envelope{
			Payload: &protocol.Envelope_ClientMatchReady{ClientMatchReady: &protocol.ClientMatchReady{RoundId: round}},
		}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, client := range []net.Conn{a, b} {
		for read(client).GetStartMatch() == nil {
		}
	}

	rules := sim.match.GetRules()
	for request := uint64(1); request <= 3; request++ {
		err := sim.handleMessage(netio.MsgWrapper{Conn: first, Msg: &protocol.Envelope{
			Payload: &protocol.Envelope_PlaceBombRequest{PlaceBombRequest: &protocol.PlaceBombRequest{
				RoundId: round, RequestId: request,
			}},
		}})
		if err != nil {
			t.Fatal(err)
		}
		for range rules.BombFuseTicks {
			sim.step(messages)
		}
		for {
			left, right := read(a), read(b)
			if !proto.Equal(left, right) {
				t.Fatal("clients received different world states")
			}
			snapshot := left.GetWorldSnapshot()
			if snapshot.GetServerTick() == sim.match.GetServerTick() {
				if snapshot.PlayerStats[firstID].Lives != 3-uint32(request) || snapshot.PlayerStats[secondID].Lives != 3 {
					t.Fatal("unexpected lives after explosion")
				}
				break
			}
		}
		for range rules.BlastDurationTicks {
			sim.step(messages)
		}
	}
	for _, client := range []net.Conn{a, b} {
		if read(client).GetPlayerEliminated().GetPlayerId() != firstID ||
			read(client).GetMatchEnded().GetWinnerId() != secondID {
			t.Fatal("unexpected elimination or winner")
		}
	}
}
