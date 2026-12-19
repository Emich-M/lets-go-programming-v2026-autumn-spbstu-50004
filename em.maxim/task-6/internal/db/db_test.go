package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"em.maxim/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("row iteration failed")
)

func runDBQueryTests(t *testing.T, query string, call func(service db.DBService) ([]string, error)) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer func() {
			_ = mockDB.Close()
		}()

		service := db.New(mockDB)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob")

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := call(service)
		require.NoError(t, err)
		require.Equal(t, []string{"Alice", "Bob"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer func() {
			_ = mockDB.Close()
		}()

		service := db.New(mockDB)

		mock.ExpectQuery(query).WillReturnError(errQuery)

		names, err := call(service)
		require.ErrorIs(t, err, errQuery)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer func() {
			_ = mockDB.Close()
		}()

		service := db.New(mockDB)

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := call(service)
		require.Error(t, err)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer func() {
			_ = mockDB.Close()
		}()

		service := db.New(mockDB)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			RowError(0, errRow)

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := call(service)
		require.ErrorIs(t, err, errRow)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBQueryTests(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBQueryTests(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
