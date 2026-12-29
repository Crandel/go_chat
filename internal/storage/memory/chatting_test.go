package memory_test

import (
	"testing"

	"github.com/Crandel/go_chat/internal/chatting"
	m "github.com/Crandel/go_chat/internal/storage/memory"
)

func TestRoomMembership(t *testing.T) {
	t.Parallel()
	s := NewTestStorage()
	alice := &chatting.Client{Nick: "alice"}
	bob := &chatting.Client{Nick: "bob"}
	s.Users["alice"] = m.User{Nick: "alice"}
	s.Users["bob"] = m.User{Nick: "bob"}

	if ok, _ := s.RoomHasUser("lobby", alice); ok {
		t.Fatal("unexpected membership before joining")
	}
	for _, client := range []*chatting.Client{alice, bob, alice} {
		if err := s.AddUserToRoom("lobby", client); err != nil {
			t.Fatal(err)
		}
		if ok, _ := s.RoomHasUser("lobby", client); !ok {
			t.Fatalf("%s missing after joining", client.Nick)
		}
	}
	if got := len(s.Rooms["lobby"].Members); got != 2 {
		t.Fatalf("got %d members after a repeated join, want 2", got)
	}

	if err := s.ExcludeFromRoom("lobby", alice); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.RoomHasUser("lobby", alice); ok {
		t.Error("alice is still in the room after leaving")
	}
	if ok, _ := s.RoomHasUser("lobby", bob); !ok {
		t.Error("removing alice also removed bob")
	}
	if err := s.ExcludeFromRoom("lobby", bob); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.RoomHasUser("lobby", bob); ok {
		t.Error("last member is still in the room after leaving")
	}
}

func TestRoomMembershipErrors(t *testing.T) {
	t.Parallel()
	s := NewTestStorage()
	client := &chatting.Client{Nick: "unknown"}
	if err := s.ExcludeFromRoom("missing", client); err == nil {
		t.Error("expected an error for an unknown room")
	}
	if err := s.AddUserToRoom("", client); err == nil {
		t.Error("expected an error for an empty room name")
	}
	if err := s.AddUserToRoom("lobby", client); err == nil {
		t.Error("expected an error for an unknown user")
	}
	if ok, _ := s.RoomHasUser("lobby", client); ok {
		t.Error("unknown user became a member")
	}
}

func TestAddExistingRoomReleasesLock(t *testing.T) {
	t.Parallel()
	s := NewTestStorage()
	for range 2 {
		if _, err := s.AddRoom("lobby"); err != nil {
			t.Fatal(err)
		}
	}
	if !s.TryLock() {
		t.Fatal("adding an existing room left storage locked")
	}
	s.Unlock()
}

func TestConcurrentRoomMembership(t *testing.T) {
	t.Parallel()
	s := NewTestStorage()
	client := &chatting.Client{Nick: "alice"}
	s.Users["alice"] = m.User{Nick: "alice"}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			if err := s.AddUserToRoom("lobby", client); err != nil {
				t.Error(err)
				return
			}
			if err := s.ExcludeFromRoom("lobby", client); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for range 100 {
		if _, err := s.ReadRooms(); err != nil {
			t.Fatal(err)
		}
		s.RoomHasUser("lobby", client)
	}
	<-done
	if ok, _ := s.RoomHasUser("lobby", client); ok {
		t.Error("alice is still in the room")
	}
}
