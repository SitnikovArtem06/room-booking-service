package roomrepository

import "errors"

var (
	ErrCreateRoom = errors.New("failed to create room")
	ErrListRooms  = errors.New("failed to list rooms")
)
