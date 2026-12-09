package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func moveSignInAndAddFreeMailDomainsToSettingsTable(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.DropColumn("password_sign_in")
		table.JSON("free_mail_domains").Default(`["gmail.com","googlemail.com","outlook.com","hotmail.com","live.com","msn.com","yahoo.com","icloud.com","me.com","aol.com","proton.me","protonmail.com","gmx.com","mail.com"]`)
	})
}
