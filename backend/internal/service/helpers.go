package service

import (
	"math/big"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func pgUUID(s string) pgtype.UUID {
	var id pgtype.UUID
	id.Scan(s)
	return id
}

func pgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

func pgTimestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func pgText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func pgInt(n int) pgtype.Int4 {
	return pgtype.Int4{Int32: int32(n), Valid: true}
}

func pgNumeric(f float64) pgtype.Numeric {
	n := new(big.Int)
	n.SetInt64(int64(f * 100))
	return pgtype.Numeric{Int: n, Exp: -2, Valid: true}
}
