package service_test

import (
	"errors"
	"testing"

	service "task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestDBService_GetNames(t *testing.T) {
	queryErr := errors.New("query error")
	rowsErr := errors.New("rows error")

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
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnError(queryErr)
			},
			errExpected: queryErr,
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
					RowError(0, rowsErr)
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			errExpected: rowsErr,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			dbService := service.New(mockDB)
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
	queryErr := errors.New("query error")
	rowsErr := errors.New("rows error")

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
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnError(queryErr)
			},
			errExpected: queryErr,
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
					RowError(0, rowsErr)
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			errExpected: rowsErr,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			dbService := service.New(mockDB)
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
