package model

import (
	"strings"
	"testing"
)

func TestSakeValidate(t *testing.T) {
	tests := []struct {
		name      string
		sake      Sake
		wantError string // エラーになる項目。空なら正常
	}{
		{"正常", Sake{Name: "獺祭", Description: "山口の純米大吟醸"}, ""},
		{"説明は省略できる", Sake{Name: "獺祭"}, ""},
		{"名前が空", Sake{}, "Name"},
		{"名前が空白のみ", Sake{Name: " 　"}, "Name"},
		{"名前が100文字", Sake{Name: strings.Repeat("酒", 100)}, ""},
		{"名前が101文字", Sake{Name: strings.Repeat("酒", 101)}, "Name"},
		{"説明が1001文字", Sake{Name: "獺祭", Description: strings.Repeat("酒", 1001)}, "Description"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.sake.Validate()
			if tt.wantError == "" {
				if len(errs) != 0 {
					t.Errorf("想定外のエラー: %v", errs)
				}
				return
			}
			if len(errs) != 1 || errs[tt.wantError] == "" {
				t.Errorf("%s のエラーだけを期待したが %v だった", tt.wantError, errs)
			}
		})
	}
}
