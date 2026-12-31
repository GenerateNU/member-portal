package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var ErrNotFound = gorm.ErrRecordNotFound

type Store struct{ db *gorm.DB }

func New(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func changedOneRow(result *gorm.DB) (bool, error) {
	return result.RowsAffected == 1, result.Error
}

func isUniqueViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == "23505"
}

func violatesConstraint(err error, names ...string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return false
	}
	for _, name := range names {
		if pgErr.ConstraintName == name {
			return true
		}
	}
	return false
}

// textArraySQL writes names into the SQL itself, so they must be constants.
func textArraySQL[Name ~string](names []Name) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = "'" + string(name) + "'"
	}
	return "ARRAY[" + strings.Join(quoted, ", ") + "]"
}
