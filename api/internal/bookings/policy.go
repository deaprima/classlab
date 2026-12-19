package bookings

import (
	"errors"

	"classlab/api/internal/httpx"
	"classlab/api/internal/roomtypes"
)

type ApprovalMode string

const (
	ModeAuto   ApprovalMode = "AUTO"
	ModeManual ApprovalMode = "MANUAL"
)

type ManualReason string

const (
	ReasonRoomPolicy       ManualReason = "ROOM_POLICY"
	ReasonOrganization     ManualReason = "ORGANIZATION"
	ReasonViolationHistory ManualReason = "VIOLATION_HISTORY"
)

var ErrRoleNotAllowed = errors.New("requester role not allowed for this room type")

type ApprovalInput struct {
	Requester            httpx.Role
	Policy               roomtypes.Policy
	ActivePoints         int
	AutoApproveMaxPoints int
}

type Decision struct {
	Mode   ApprovalMode
	Reason ManualReason
}

func DecideApproval(in ApprovalInput) (Decision, error) {
	if !in.Policy.CanRequest(in.Requester) {
		return Decision{}, ErrRoleNotAllowed
	}
	switch {
	case in.Requester == httpx.RoleOrganisasi:
		return Decision{ModeManual, ReasonOrganization}, nil
	case in.Policy.ApprovalPolicy != "AUTO_IF_ELIGIBLE":
		return Decision{ModeManual, ReasonRoomPolicy}, nil
	case in.AutoApproveMaxPoints <= 0:
		return Decision{ModeManual, ReasonRoomPolicy}, nil
	case in.ActivePoints >= in.AutoApproveMaxPoints:
		return Decision{ModeManual, ReasonViolationHistory}, nil
	}
	return Decision{Mode: ModeAuto}, nil
}
