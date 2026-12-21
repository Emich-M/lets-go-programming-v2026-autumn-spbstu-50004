package db_test

import (
	"errors"
	"testing"

	"github.com/BinaryKenny/task-6/internal/db"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var errTest = errors.New("test error")

type testCase struct {
	name        string
	rows        *sqlmock.Rows
	queryErr    error
	want        []string
	wantErr     error
	wantErrText string
}

func newCases() []testCase {
	return []testCase{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Sanya"),
			want: []string{"Ivan", "Sanya"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
		{
			name:        "query error",
			queryErr:    errTest,
			wantErr:     errTest,
			wantErrText: "db query",
		},
		{
			name:        "scan error on NULL",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErrText: "rows scanning",
		},
		{
			name: "rows error on second row",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Sanya").
				RowError(1, errTest),
			wantErr:     errTest,
			wantErrText: "rows error",
		},
	}
}

func runCases(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, testCase := range newCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() { _ = mockDB.Close() }()

			expect := mock.ExpectQuery(query)
			if testCase.queryErr != nil {
				expect.WillReturnError(testCase.queryErr)
			} else {
				expect.WillReturnRows(testCase.rows)
			}

			got, err := call(db.New(mockDB))

			if testCase.wantErrText == "" {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)
			} else {
				require.ErrorContains(t, err, testCase.wantErrText)
				require.Nil(t, got)

				if testCase.wantErr != nil {
					require.ErrorIs(t, err, testCase.wantErr)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runCases(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runCases(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
