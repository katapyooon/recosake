package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"recosake/internal/model"
)

// SakeStore は sakes テーブルを読み書きする。
type SakeStore struct {
	db *gorm.DB
}

func NewSakeStore(db *gorm.DB) *SakeStore {
	return &SakeStore{db: db}
}

func (s *SakeStore) List(ctx context.Context) ([]model.Sake, error) {
	var sakes []model.Sake
	err := s.db.WithContext(ctx).Order("id DESC").Find(&sakes).Error
	return sakes, err
}

func (s *SakeStore) Get(ctx context.Context, id int64) (model.Sake, error) {
	var sake model.Sake
	// First(&sake, id) は id が 0 だと条件なしになり先頭の行を返すため、Where で明示する
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&sake).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Sake{}, ErrNotFound
	}
	return sake, err
}

// Create は登録したレコードの ID を返す。
func (s *SakeStore) Create(ctx context.Context, sake model.Sake) (int64, error) {
	err := s.db.WithContext(ctx).Create(&sake).Error
	return sake.ID, err
}

func (s *SakeStore) Update(ctx context.Context, sake model.Sake) error {
	// Updates は空文字や 0 の項目を無視するため、更新する項目を Select で明示する。
	// updated_at は GORM が自動で更新する。
	result := s.db.WithContext(ctx).Model(&model.Sake{}).Where("id = ?", sake.ID).
		Select("Name", "Description").Updates(sake)
	return affected(result)
}

func (s *SakeStore) Delete(ctx context.Context, id int64) error {
	return affected(s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Sake{}))
}
