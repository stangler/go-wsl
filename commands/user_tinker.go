package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// UserTinker creates, fetches and deletes a User (tinker-style exercise).
type UserTinker struct{}

func (*UserTinker) Name() string        { return "user:tinker" }
func (*UserTinker) Description() string { return "Create, fetch and delete a User" }

func (*UserTinker) Run(ctx context.Context, c *console.Console) error {
	// Clean up leftovers from a previous run.
	if _, err := db.Table("users").Where("email", "=", "test@example.com").Delete(ctx); err != nil {
		return err
	}

	// 1. Create one User (password is a plain placeholder for this throwaway row).
	user := models.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password",
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	c.Successf("[create] id=%d name=%s email=%s", user.ID, user.Name, user.Email)

	// 2. Fetch it back.
	found, err := model.Find[models.User](ctx, user.ID)
	if err != nil {
		return err
	}
	c.Successf("[find] id=%d email=%s", found.ID, found.Email)

	all, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}
	c.Successf("[all] count=%d", len(all))

	// 3. Delete it.
	if err := model.Delete(ctx, &user); err != nil {
		return err
	}
	c.Successf("[delete] done")

	// 4. Confirm it is gone.
	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return err
	}
	c.Successf("[count] %d", count)

	return nil
}
