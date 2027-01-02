// Package store は DB アクセスを担当する。
package store

import (
	"errors"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ErrNotFound は対象のレコードが存在しないことを表す。
var ErrNotFound = errors.New("record not found")

// Open は DB に接続する。接続できない場合はエラーを返す。
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.NewSlogLogger(slog.Default(), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			IgnoreRecordNotFoundError: true,        // 404 として扱うのでログには出さない
			LogLevel:                  logger.Warn, // logger.Info にすると全ての SQL が出る
		}),
	})
}

// affected は更新・削除の対象が1行もなければ ErrNotFound を返す。
func affected(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
