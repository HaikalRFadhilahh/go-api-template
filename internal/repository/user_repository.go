package repository

import "database/sql"

type UserRepository interface {
	GetDataUser() ([]map[string]interface{}, error)
}

type userRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		DB: db,
	}
}

func (ur *userRepository) GetDataUser() ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{
			"name": "Haikal R Fadhilah",
		},
		{
			"name": "Adrian Pedri",
		},
	}, nil
}
