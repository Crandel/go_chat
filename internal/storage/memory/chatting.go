package memory

import (
	"math/rand"
	"slices"
	"time"

	cht "github.com/Crandel/go_chat/internal/chatting"
	lg "github.com/Crandel/go_chat/internal/logging"
)

func (str *Storage) WriteMessage(u *cht.Client, r *cht.Room, msg string) error {
	rand.Seed(time.Now().UnixNano())
	id := rand.Int()
	str.Messages[id] = Message{
		ID:       id,
		UserID:   UserId(u.Nick),
		RoomName: r.Name,
		Payload:  msg,
		Created:  time.Now(),
	}
	return nil
}

func (str *Storage) ExcludeFromRoom(roomName string, u *cht.Client) error {
	const op lg.Stk = "memory.ExcludeFromRoom"
	str.Lock()
	defer str.Unlock()
	mr, exists := str.Rooms[roomName]
	if !exists {
		return lg.New(op, "No room with name "+roomName)
	}
	if i := slices.Index(mr.Members, UserId(u.Nick)); i >= 0 {
		mr.Members = slices.Delete(mr.Members, i, i+1)
		str.Rooms[roomName] = mr
	}
	return nil
}

func (str *Storage) AddUserToRoom(name string, c *cht.Client) error {
	const op lg.Stk = "memory.AddUserToRoom"
	if _, err := str.AddRoom(name); err != nil {
		return err
	}

	str.Lock()
	defer str.Unlock()
	ru, exists := str.Users[UserId(c.Nick)]
	if !exists {
		return lg.New(op, "No user with id "+c.Nick)
	}
	mr := str.Rooms[name]
	if !slices.Contains(mr.Members, ru.Nick) {
		mr.Members = append(mr.Members, ru.Nick)
		str.Rooms[name] = mr
	}
	return nil
}

func (str *Storage) RoomHasUser(name string, c *cht.Client) (bool, int) {
	str.RLock()
	defer str.RUnlock()
	return slices.Contains(str.Rooms[name].Members, UserId(c.Nick)), 0
}
