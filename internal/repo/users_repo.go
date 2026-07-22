package repo

import (
	"context"
	"errors"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	// data []model.User
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (r *UserRepo) Create(data *model.CreateUserRequest) (*model.User, error) {

	query := `INSERT INTO users(email, pass)
	VALUES($1,$2)
	RETURNING id_user,email,pass,createdat,updatedat,profile`

	var user model.User

	err := r.db.QueryRow(context.Background(), query, data.Email, data.Pass).Scan(
		&user.ID, &user.Email, &user.Pass, &user.CreatedAt, &user.UpdatedAt, &user.Profile,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	query := `SELECT id_user,email,pass,createdat,updatedat,profile FROM users WHERE email=$1`

	var user model.User

	err := r.db.QueryRow(
		context.Background(), query, email,
	).Scan(
		&user.ID, &user.Email, &user.Pass, &user.CreatedAt, &user.UpdatedAt, &user.Profile,
	)

	if err != nil {
		return nil, errors.New("user tidak di temukan . . .")
	}

	return &user, nil
}

func (r *UserRepo) FindAll() ([]model.User, error) {
	query := `
	SELECT id_user,email,pass,createdat,updatedat,profile
	FROM users
	ORDER BY  id_user ASC`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User

	for rows.Next() {
		var user model.User

		err := rows.Scan(
			&user.ID, &user.Email, &user.Pass, &user.CreatedAt, &user.UpdatedAt, &user.Profile,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *UserRepo) FindByID(id int) (*model.User, error) {
	query := `
	SELECT id_user,email,pass,createdat,updatedat,profile
	FROM users
	WHERE id_user=$1`

	var user model.User

	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&user.ID, &user.Email, &user.Pass, &user.CreatedAt, &user.UpdatedAt, &user.Profile,
	)
	if err != nil {
		return nil, errors.New("user tidak di temukan . . .")
	}

	return &user, nil
}

func (r *UserRepo) Update(id int, data *model.CreateUserRequest) (*model.User, error) {
	query := `
	UPDATE users SET email=$1, pass=$2, updatedat=NOW() WHERE id_user=$3
	RETURNING id_user,email,pass,createdat,updatedat,profile`

	var user model.User

	err := r.db.QueryRow(context.Background(), query, data.Email, data.Pass, id).Scan(
		&user.ID, &user.Email, &user.Pass, &user.CreatedAt, &user.UpdatedAt, &user.Profile,
	)
	if err != nil {
		return nil, errors.New("user tidak di temukan . . .")
	}
	return &user, nil
}

func (r *UserRepo) Delete(id int) error {
	query := `DELETE FROM users WHERE id_user=$1`

	result, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("user tidak di temukan . . .")
	}
	return nil
}

func (r *UserRepo) UpdateProfile(id int, profile *string) error {

	query := `UPDATE users SET profile=$1, updatedat=NOW() WHERE id_user=$2`

	results, err := r.db.Exec(context.Background(), query, profile, id)
	if err != nil {
		return err
	}

	if results.RowsAffected() == 0 {
		return errors.New("user tidak di temukan . . .")
	}
	return nil
}
