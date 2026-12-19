// Package roomtypes reads the per-room-type policy (BR-20).
package roomtypes

import (
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"classlab/api/internal/httpx"
	"classlab/api/internal/platform/db/dbgen"
)

type Policy struct {
	Type           string
	Label          string
	ApproverRoles  []httpx.Role
	RequesterRoles []httpx.Role
	ApprovalPolicy string
	LetterRequired bool
	OpenMinute     int // minutes after midnight WIB
	CloseMinute    int
	MinDuration    time.Duration
	MaxDuration    time.Duration
	MaxAdvanceDays int
	UpdatedAt      time.Time
}

func (p Policy) CanApprove(role httpx.Role) bool {
	return slices.Contains(p.ApproverRoles, role)
}

func (p Policy) CanManageRooms(role httpx.Role) bool {
	return role == httpx.RoleAdmin || p.CanApprove(role)
}

func (p Policy) CanRequest(role httpx.Role) bool {
	return slices.Contains(p.RequesterRoles, role)
}

type policyRow struct {
	RoomType       dbgen.RoomType
	Label          string
	ApproverRoles  []string
	RequesterRoles []string
	ApprovalPolicy dbgen.ApprovalPolicy
	LetterRequired bool
	OpenTime       pgtype.Time
	CloseTime      pgtype.Time
	MinDurationMin int32
	MaxDurationMin int32
	MaxAdvanceDays int32
	UpdatedAt      time.Time
}

func fromRow(r policyRow) Policy {
	return Policy{
		Type:           string(r.RoomType),
		Label:          r.Label,
		ApproverRoles:  toRoles(r.ApproverRoles),
		RequesterRoles: toRoles(r.RequesterRoles),
		ApprovalPolicy: string(r.ApprovalPolicy),
		LetterRequired: r.LetterRequired,
		OpenMinute:     minutesOfDay(r.OpenTime.Microseconds),
		CloseMinute:    minutesOfDay(r.CloseTime.Microseconds),
		MinDuration:    time.Duration(r.MinDurationMin) * time.Minute,
		MaxDuration:    time.Duration(r.MaxDurationMin) * time.Minute,
		MaxAdvanceDays: int(r.MaxAdvanceDays),
		UpdatedAt:      r.UpdatedAt,
	}
}

func toRoles(in []string) []httpx.Role {
	out := make([]httpx.Role, len(in))
	for i, r := range in {
		out[i] = httpx.Role(r)
	}
	return out
}

func minutesOfDay(micros int64) int {
	return int(micros / int64(time.Minute/time.Microsecond))
}
