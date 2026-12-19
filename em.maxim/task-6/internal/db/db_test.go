package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"em.maxim/task-6/internal/db"
)

var errTest = errors.New("test error")

type dbTestCase struct {
	name        string
	rows        *sqlmock.Rows
	queryErr    error
	want        []string
	wantErr     error
	wantErrText string
}

func newDBTestCases() []dbTestCase {
	return []dbTestCase{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"),
			want: []string{"Alice", "Bob"},
		},
		{
			name: "empty_result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
		{
			name:        "query_error",
			queryErr:    errTest,
			wantErr:     errTest,
			wantErrText: "db query",
		},
		{
			name:        "scan_error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErrText: "rows scanning",
		},
		{
			name: "rows_error",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob").
				RowError(1, errTest),
			wantErr:     errTest,
			wantErrText: "rows error",
		},
	}
}

func runDBCases(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, tc := range newDBTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				_ = mockDB.Close()
			}()

			exp := mock.ExpectQuery(query)
			if tc.queryErr != nil {
				exp.WillReturnError(tc.queryErr)
			} else {
				exp.WillReturnRows(tc.rows)
			}

			got, err := call(db.New(mockDB))
			if tc.wantErrText == "" {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			} else {
				require.ErrorContains(t, err, tc.wantErrText)
				require.Nil(t, got)

				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBCases(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBCases(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
