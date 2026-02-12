package repository

import (
	"database/sql"
	"errors"

	"Golang_CRUD/internal/models"
)

type PostgresUserRepo struct {
	db *sql.DB
}

func NewPostgresUserRepo(db *sql.DB) *PostgresUserRepo {
	return &PostgresUserRepo{db: db}
}

func (r *PostgresUserRepo) Create(u models.User) (models.User, error) {
	err := r.db.QueryRow(
		`INSERT INTO users (name, email, password) VALUES ($1,$2,$3) RETURNING id`,
		u.Name, u.Email, u.Password,
	).Scan(&u.ID)

	return u, err
}

func (r *PostgresUserRepo) FindAll() ([]models.User, error) {
	rows, err := r.db.Query(`SELECT id, name, email, password FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Password); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *PostgresUserRepo) FindByID(id int) (models.User, bool, error) {
	var u models.User
	err := r.db.QueryRow(`SELECT id, name, email, password FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Password)

	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, false, nil
	}
	return u, err == nil, err
}

func (r *PostgresUserRepo) Update(id int, u models.User) (models.User, bool, error) {
	res, err := r.db.Exec(
		`UPDATE users SET name=$1, email=$2, password=$3, updated_at=NOW() WHERE id=$4`,
		u.Name, u.Email, u.Password, id,
	)
	if err != nil {
		return models.User{}, false, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return models.User{}, false, nil
	}
	u.ID = id
	return u, true, nil
}

func (r *PostgresUserRepo) Delete(id int) (bool, error) {
	res, err := r.db.Exec(`DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return false, err
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}
