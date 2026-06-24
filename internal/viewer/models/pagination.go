package models

import (
	"encoding/base64"
	"encoding/json"
)

type PaginationInfo struct {
	NextCursor string `json:"next_cursor,omitempty"`
}

type Cursor struct {
	ID         int  `json:"id"`
	PointsNext bool `json:"points_next"`
}

func CreateCursor(id int, pointsNext bool) Cursor {
	return Cursor{
		ID:         id,
		PointsNext: pointsNext,
	}
}

func EncodeCursor(c Cursor) string {
	serializedCursor, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(serializedCursor)
}

func DecodeCursor(cursorStr string) (Cursor, error) {
	var cur Cursor
	decodedCursor, err := base64.StdEncoding.DecodeString(cursorStr)
	if err != nil {
		return cur, err
	}

	if err := json.Unmarshal(decodedCursor, &cur); err != nil {
		return cur, err
	}
	return cur, nil
}
