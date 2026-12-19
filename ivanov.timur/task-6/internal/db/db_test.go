package db_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	db "task-6/internal/db"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	errQuery sentinelError = "query error"
	errRows  sentinelError = "rows error"
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	testTable := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expected    []string
		errExpected error
		expectScan  bool
	}{
		{
			name: "success with multiple names",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Gena228")
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			expected: []string{"Ivan", "Gena228"},
		},
		{
			name: "success with empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			expected: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnError(errQuery)
			},
			errExpected: errQuery,
		},
		{
			name: "scan error on nil value",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			expectScan: true,
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					RowError(0, errRows)
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			errExpected: errRows,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, mockErr := sqlmock.New()
			require.NoError(t, mockErr)

			dbService := db.New(mockDB)

			tc.setupMock(mock)

			names, err := dbService.GetNames()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, names)
				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			if tc.expectScan {
				require.Error(t, err)
				require.Contains(t, err.Error(), "rows scanning")
				require.Nil(t, names)
				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expected, names)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	testTable := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expected    []string
		errExpected error
		expectScan  bool
	}{
		{
			name: "success with unique names",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Gena228")
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			expected: []string{"Ivan", "Gena228"},
		},
		{
			name: "success with empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			expected: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnError(errQuery)
			},
			errExpected: errQuery,
		},
		{
			name: "scan error on nil value",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			expectScan: true,
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					RowError(0, errRows)
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			errExpected: errRows,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, mockErr := sqlmock.New()
			require.NoError(t, mockErr)

			dbService := db.New(mockDB)

			tc.setupMock(mock)

			values, err := dbService.GetUniqueNames()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, values)
				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			if tc.expectScan {
				require.Error(t, err)
				require.Contains(t, err.Error(), "rows scanning")
				require.Nil(t, values)
				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expected, values)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
