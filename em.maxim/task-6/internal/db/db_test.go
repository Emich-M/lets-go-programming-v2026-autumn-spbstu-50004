package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"em.maxim/task-6/internal/db"
)

var (
	errSelectExecution = errors.New("select execution error")
	errCursorReading   = errors.New("cursor reading error")
)

type dbTestRow struct {
	testName    string
	rowsData    []any
	queryErr    error
	rowErr      error
	expectError bool
	expected    []string
}

func runDBTests(t *testing.T, query string, getMethod func(service db.DBService) ([]string, error)) {
	t.Helper()

	testTable := []dbTestRow{
		{
			testName: "valid_rows",
			rowsData: []any{"Sofia", "Artem"},
			expected: []string{"Sofia", "Artem"},
		},
		{
			testName:    "select_error",
			queryErr:    errSelectExecution,
			expectError: true,
		},
		{
			testName:    "scan_error",
			rowsData:    []any{nil},
			expectError: true,
		},
		{
			testName:    "cursor_error",
			rowsData:    []any{"Sofia"},
			rowErr:      errCursorReading,
			expectError: true,
		},
	}

	for _, testRow := range testTable {
		t.Run(testRow.testName, func(subT *testing.T) {
			subT.Parallel()

			mockDB, dbMock, errOpen := sqlmock.New()
			require.NoError(subT, errOpen)

			defer func() {
				_ = mockDB.Close()
			}()

			expectedQuery := dbMock.ExpectQuery(query)
			if testRow.queryErr != nil {
				expectedQuery.WillReturnError(testRow.queryErr)
			} else {
				mockRows := sqlmock.NewRows([]string{"name"})
				for _, item := range testRow.rowsData {
					mockRows.AddRow(item)
				}

				if testRow.rowErr != nil {
					mockRows.RowError(0, testRow.rowErr)
				}

				expectedQuery.WillReturnRows(mockRows)
			}

			actual, errCall := getMethod(db.New(mockDB))
			if testRow.expectError {
				require.Error(subT, errCall)
				require.Nil(subT, actual)
			} else {
				require.NoError(subT, errCall)
				require.Equal(subT, testRow.expected, actual)
			}

			require.NoError(subT, dbMock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
