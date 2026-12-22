package factories

import (
	"context"

	"go.laravel.com/factory"

	"app/actions"
	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
}).AfterCreating(func(ctx context.Context, user *models.User) error {
	_, err := actions.CreateWorkspace(ctx, user.ID, models.DefaultWorkspaceName)
	return err
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
