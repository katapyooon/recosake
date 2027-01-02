package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	sakeNameMaxLength        = 100
	sakeDescriptionMaxLength = 1000
)

// Sake は商品（日本酒）を表す。
type Sake struct {
	ID          int64
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Validate は項目名をキーとしたエラーメッセージを返す。問題がなければ空になる。
func (s Sake) Validate() map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(s.Name) == "" {
		errs["Name"] = "名前を入力してください"
	} else if utf8.RuneCountInString(s.Name) > sakeNameMaxLength {
		errs["Name"] = "名前は100文字以内で入力してください"
	}
	if utf8.RuneCountInString(s.Description) > sakeDescriptionMaxLength {
		errs["Description"] = "説明は1000文字以内で入力してください"
	}
	return errs
}
