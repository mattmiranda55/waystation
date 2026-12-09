package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// CheckManager rejects a deactivated manager, and one who already reports to the user, which would loop the org chart.
// Pass a userID of 0 for someone who isn't a user yet.
func CheckManager(ctx context.Context, managerID, userID int64) error {
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}

	byID := make(map[int64]models.User, len(users))
	for _, user := range users {
		byID[user.ID] = user
	}

	if byID[managerID].Status == models.Deactivated {
		return invalid("manager_id", "Pick a manager who is still active.")
	}

	for id := &managerID; id != nil; id = byID[*id].ManagerID {
		if *id == userID {
			return invalid("manager_id", "Pick a manager who doesn't report to them.")
		}
	}

	return nil
}
