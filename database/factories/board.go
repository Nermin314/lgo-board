package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Board needs its owner set: Board.For("owner", user) won't add the
// membership, so tests use tests.BoardOf instead.
var Board = factory.New(func(fake *factory.Faker) models.Board {
	return models.Board{Name: fake.Words(2)}
})
