package user

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type UserRepo struct {
	db     *sql.DB
	dbPath string
}

func (ur *UserRepo) Open() error {
	db, err := sql.Open("sqlite3", ur.dbPath)
	if err != nil {
		return err
	}
	ur.db = db
	return nil
}

func (ur *UserRepo) Close() error {
	return ur.db.Close()
}

func NewUserRepo(dbPath string) (*UserRepo, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
		"id" TEXT NOT NULL PRIMARY KEY,
		"name" TEXT,
		"age" INTEGER
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	return &UserRepo{db: db, dbPath: dbPath}, nil
}

func (ur *UserRepo) Get(id string) (*UserDTO, error) {
	if err := ur.Open(); err != nil {
		return nil, err
	}
	defer ur.Close()
	row := ur.db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id)
	var user UserDTO
	err := row.Scan(&user.ID, &user.Name, &user.Age)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepo) List() (*[]UserDTO, error) {
	if err := ur.Open(); err != nil {
		return nil, err
	}
	defer ur.Close()
	rows, err := ur.db.Query("SELECT id, name, age FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []UserDTO
	for rows.Next() {
		var user UserDTO
		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return &users, nil
}

func (ur *UserRepo) Create(user *UserDTO) error {
	if err := ur.Open(); err != nil {
		return err
	}
	defer ur.Close()
	_, err := ur.db.Exec("INSERT INTO users (id, name, age) VALUES (?, ?, ?)", user.ID, user.Name, user.Age)
	return err
}
func (ur *UserRepo) Update(user *UserDTO) error {
	if err := ur.Open(); err != nil {
		return err
	}
	defer ur.Close()
	_, err := ur.db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", user.Name, user.Age, user.ID)
	return err
}
func (ur *UserRepo) Delete(id string) error {
	if err := ur.Open(); err != nil {
		return err
	}
	defer ur.Close()
	_, err := ur.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}
