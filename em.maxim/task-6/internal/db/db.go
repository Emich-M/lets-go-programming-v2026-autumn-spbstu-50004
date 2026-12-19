package db

import (
	"database/sql"
	"fmt"
)

type Database interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

type Service struct {
	database Database
}

func New(database Database) Service {
	return Service{
		database: database,
	}
}

func (service Service) GetNames() ([]string, error) {
	const query = "SELECT name FROM users"

	rows, err := service.database.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}

	defer func() {
		_ = rows.Close()
	}()

	var names []string

	for rows.Next() {
		var userName string

		if err := rows.Scan(&userName); err != nil {
			return nil, fmt.Errorf("scan user name: %w", err)
		}

		names = append(names, userName)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	return names, nil
}

func (service Service) GetUniqueNames() ([]string, error) {
	const query = "SELECT DISTINCT name FROM users"

	rows, err := service.database.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query unique users: %w", err)
	}

	defer func() {
		_ = rows.Close()
	}()

	var names []string

	for rows.Next() {
		var userName string

		if err := rows.Scan(&userName); err != nil {
			return nil, fmt.Errorf("scan unique user name: %w", err)
		}

		names = append(names, userName)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate unique rows: %w", err)
	}

	return names, nil
}
