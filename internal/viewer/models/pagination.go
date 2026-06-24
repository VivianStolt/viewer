package models

import (
	"encoding/base64"
	"encoding/json"
)

type PaginationInfo struct {
	NextCursor string `json:"next_cursor,omitempty"`
}

type Cursor map[string]any

func CreateCursor(id string, pointsNext bool) Cursor {
	return Cursor{
		"id":          id,
		"points_next": pointsNext,
	}
}

func EncodeCursor(c Cursor) string {
	if len(c) == 0 {
		return ""
	}

	serializedCursor, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	encodedCursor := base64.StdEncoding.EncodeToString(serializedCursor)
	return encodedCursor
}

func DecodeCursor(cursor string) (Cursor, error) {
	decodedCursor, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}

	var cur Cursor

	if err := json.Unmarshal(decodedCursor, &cur); err != nil {
		return nil, err
	}
	return cur, nil
}
