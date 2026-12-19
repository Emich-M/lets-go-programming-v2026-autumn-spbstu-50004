package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"em.maxim/task-6/internal/db"
)

var (
	errDBDown    = errors.New("db down")
	errRowsError = errors.New("rows error")
)

func TestService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expected    []string
		expectError bool
	}{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob")
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected: []string{"Alice", "Bob"},
		},
		{
			name: "empty rows",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT name FROM users").WillReturnError(errDBDown)
			},
			expectError: true,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expectError: true,
		},
		{
			name: "rows err",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					RowError(0, errRowsError)
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		currentCase := testCase

		t.Run(currentCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				_ = mockDB.Close()
			}()

			currentCase.setupMock(mock)

			service := db.New(mockDB)
			names, err := service.GetNames()

			if currentCase.expectError {
				require.Error(t, err)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, currentCase.expected, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
