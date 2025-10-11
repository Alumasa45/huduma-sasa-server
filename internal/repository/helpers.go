package repository

import (
	"encoding/json"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// UUID conversion helpers
func stringToUUID(id string) pgtype.UUID {
	parsedUUID, err := uuid.Parse(id)
	if err != nil {
		return pgtype.UUID{Valid: false}
	}
	return pgtype.UUID{Bytes: parsedUUID, Valid: true}
}

func uuidToString(uuidVal pgtype.UUID) string {
	if !uuidVal.Valid {
		return ""
	}
	return uuid.UUID(uuidVal.Bytes).String()
}

// JSON helpers
func toJSONB(data interface{}) []byte {
	bytes, _ := json.Marshal(data)
	return bytes
}

func fromJSONB(jsonb []byte, target interface{}) error {
	if len(jsonb) == 0 {
		return nil
	}
	return json.Unmarshal(jsonb, target)
}

// Nullable time helpers
func toTimestamptz(t interface{}) pgtype.Timestamptz {
	switch v := t.(type) {
	case nil:
		return pgtype.Timestamptz{Valid: false}
	case *time.Time:
		if v == nil {
			return pgtype.Timestamptz{Valid: false}
		}
		return pgtype.Timestamptz{Time: *v, Valid: true}
	case time.Time:
		return pgtype.Timestamptz{Time: v, Valid: true}
	default:
		return pgtype.Timestamptz{Valid: false}
	}
}

func fromTimestamptz(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	return &ts.Time
}

// String pointer helpers
func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Text field helpers
func textToString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// Bool field helpers
func boolToBool(b pgtype.Bool) bool {
	if !b.Valid {
		return false
	}
	return b.Bool
}

// String to Text conversion
func stringToText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

// IP address helpers
func stringToIP(ipStr string) *netip.Addr {
	if ipStr == "" {
		return nil
	}
	ip, err := netip.ParseAddr(ipStr)
	if err != nil {
		return nil
	}
	return &ip
}

func ipToString(ip *netip.Addr) string {
	if ip == nil {
		return ""
	}
	return ip.String()
}

// UUID pointer helpers
func uuidPtrFromStringPtr(s *string) pgtype.UUID {
	if s == nil {
		return pgtype.UUID{Valid: false}
	}
	return stringToUUID(*s)
}

func stringPtrFromUUIDPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	str := uuidToString(u)
	return &str
}

// Bool conversion helpers
func boolToPgBool(b bool) pgtype.Bool {
	return pgtype.Bool{Bool: b, Valid: true}
}
