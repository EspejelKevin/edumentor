package repositories

import (
	"context"

	"github.com/EspejelKevin/edumentor/src/internal/database"
	"github.com/EspejelKevin/edumentor/src/internal/domain"
	"gorm.io/gorm"
)

type MySQLRepository struct {
	session database.Database
}

func NewMySQLRepository(session database.Database) *MySQLRepository {
	return &MySQLRepository{session}
}

func (mysql *MySQLRepository) GetUserByEmail(email string) (*domain.User, error) {
	db := mysql.session.GetDB()
	ctx := context.Background()

	user, err := gorm.G[domain.User](db).Where("email = ?", email).First(ctx)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (mysql *MySQLRepository) CreateUser(user domain.User) error {
	db := mysql.session.GetDB()
	ctx := context.Background()

	err := gorm.G[domain.User](db).Create(ctx, &user)
	if err != nil {
		return err
	}

	return nil
}
