package memory

import (
	"time"

	lg "github.com/Crandel/go_chat/internal/logging"
)

const EmptyRoomNameError = "Room name could not be empty"

func (str *Storage) AddRoom(rn string) (string, error) {
	const op lg.Stk = "memory.AddRoom"
	if rn == "" {
		return "", lg.New(
			op, EmptyRoomNameError,
		)
	}
	str.Lock()
	defer str.Unlock()
	if str.Rooms == nil {
		str.Rooms = make(map[string]Room)
	}
	if _, exists := str.Rooms[rn]; !exists {
		str.Rooms[rn] = Room{Name: rn, Created: time.Now()}
	}
	return rn, nil
}
