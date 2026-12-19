// Package seed loads development data.
package seed

import (
	"context"
	"errors"
	"fmt"

	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/db"
	"classlab/api/internal/platform/db/dbgen"
	"classlab/api/internal/platform/password"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const DevPassword = "classlab-dev-2026"

const (
	orgUnitName  = "Rumpun TI"
	tuIdentifier = "198203152008012002"
)

type account struct {
	Identifier string
	Name       string
	Email      string
	Role       dbgen.UserRole
	PicName    string // organisation accounts only (BR-18)
	PicPhone   string
}

var accounts = []account{
	{"197501012000011001", "Dr. Budi Santoso (Admin)", "admin@classlab.test", dbgen.UserRoleADMIN, "", ""},
	{"198203152008012002", "Siti Rahma (TU)", "tu@classlab.test", dbgen.UserRoleTU, "", ""},
	{"197805202005011003", "Dr. Hendra Wijaya (Kalab)", "kalab@classlab.test", dbgen.UserRoleKALAB, "", ""},
	{"199001102015011003", "Agus Prasetyo (OB)", "ob@classlab.test", dbgen.UserRoleOB, "", ""},
	{"HIMA-TI", "HIMA Teknik Informatika", "hima@classlab.test", dbgen.UserRoleORGANISASI, "Rizky Maulana", "081234567890"},
	{"2021101001", "Andi Pratama", "andi@classlab.test", dbgen.UserRoleMAHASISWA, "", ""},
	{"2021101002", "Bunga Lestari", "bunga@classlab.test", dbgen.UserRoleMAHASISWA, "", ""},
	{"2021101003", "Citra Dewi", "citra@classlab.test", dbgen.UserRoleMAHASISWA, "", ""},
	{"2021101004", "Dimas Saputra", "dimas@classlab.test", dbgen.UserRoleMAHASISWA, "", ""},
	{"2021101005", "Eka Wijaya", "eka@classlab.test", dbgen.UserRoleMAHASISWA, "", ""},
}

func optional(v string) pgtype.Text { return pgtype.Text{String: v, Valid: v != ""} }

func identifiers() []string {
	ids := make([]string, len(accounts))
	for i, a := range accounts {
		ids[i] = a.Identifier
	}
	return ids
}

type Result struct{ Accounts, Rooms, Schedules int }

func Run(ctx context.Context, pool *db.Pool, hasher *password.Hasher, clk clock.Clock) (res Result, err error) {
	q := dbgen.New(pool)
	now := clk.Now()

	unit, err := q.GetOrgUnitByNameAndType(ctx, dbgen.GetOrgUnitByNameAndTypeParams{Name: orgUnitName, Type: dbgen.OrgUnitTypeRUMPUN})
	if errors.Is(err, pgx.ErrNoRows) {
		unit, err = q.CreateOrgUnit(ctx, dbgen.CreateOrgUnitParams{Type: dbgen.OrgUnitTypeRUMPUN, Name: orgUnitName, CreatedAt: now})
	}
	if err != nil {
		return res, fmt.Errorf("ensuring org unit: %w", err)
	}

	hash, err := hasher.Hash(DevPassword)
	if err != nil {
		return res, fmt.Errorf("hashing seed password: %w", err)
	}

	for _, a := range accounts {
		n, err := q.SeedUser(ctx, dbgen.SeedUserParams{
			OrgUnitID: unit.ID, Identifier: a.Identifier, Name: a.Name, Email: optional(a.Email),
			PasswordHash: hash, Role: a.Role, PicName: optional(a.PicName), PicPhone: optional(a.PicPhone), CreatedAt: now,
		})
		if err != nil {
			return res, fmt.Errorf("seeding %s: %w", a.Identifier, err)
		}
		res.Accounts += int(n)
	}

	owner, err := q.GetUserForLogin(ctx, tuIdentifier)
	if err != nil {
		return res, fmt.Errorf("looking up schedule owner: %w", err)
	}
	res.Rooms, res.Schedules, err = seedRooms(ctx, q, unit.ID, owner.ID, now)
	return res, err
}

func AssertNoDevAccounts(ctx context.Context, pool *db.Pool) error {
	n, err := dbgen.New(pool).CountActiveUsersByIdentifiers(ctx, identifiers())
	if err != nil {
		return fmt.Errorf("checking for dev seed accounts: %w", err)
	}
	if n > 0 {
		return fmt.Errorf("%d active dev seed account(s) found; deactivate them before running in production", n)
	}
	return nil
}

func Accounts() []string {
	out := make([]string, len(accounts))
	for i, a := range accounts {
		out[i] = fmt.Sprintf("%-9s %s", a.Role, a.Identifier)
	}
	return out
}
