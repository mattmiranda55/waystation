package models

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// Editable is whose records a user can edit. Admins edit everything. Managers edit what anyone in their
// team tree owns, plus records with no owner so they can hand them out. Everyone else edits only their own.
type Editable struct {
	All     bool
	Owners  []int64
	Unowned bool
}

func (e Editable) Allows(ownerID *int64) bool {
	if e.All {
		return true
	}
	if ownerID == nil {
		return e.Unowned
	}

	return slices.Contains(e.Owners, *ownerID)
}

func EditableBy(ctx context.Context, user *User) (Editable, error) {
	switch user.Role {
	case Admin:
		return Editable{All: true}, nil
	case Manager:
		team, err := TeamOf(ctx, user.ID)
		return Editable{Owners: team, Unowned: true}, err
	}

	return Editable{Owners: []int64{user.ID}}, nil
}

// TeamOf is the user and everyone who reports to them, directly or through other managers.
func TeamOf(ctx context.Context, userID int64) ([]int64, error) {
	team := []int64{userID}
	seen := map[int64]bool{userID: true}
	for frontier := team; len(frontier) > 0; {
		reports, err := db.Table("users").WhereIn("manager_id", frontier).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, err
		}
		frontier = nil
		for _, id := range reports {
			if !seen[id] {
				seen[id] = true
				team = append(team, id)
				frontier = append(frontier, id)
			}
		}
	}

	return team, nil
}

func canEdit(ctx context.Context, user *User, ownerID *int64) error {
	editable, err := EditableBy(ctx, user)
	if err != nil {
		return err
	}

	return auth.Allow(editable.Allows(ownerID))
}
