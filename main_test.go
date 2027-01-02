package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"recosake/internal/handler"
	"recosake/internal/model"
	"recosake/internal/store"
)

// fakeSakeStore は DB の代わりにメモリ上へ保存する。
type fakeSakeStore map[int64]model.Sake

func (f fakeSakeStore) List(context.Context) ([]model.Sake, error) {
	var sakes []model.Sake
	for _, s := range f {
		sakes = append(sakes, s)
	}
	return sakes, nil
}

func (f fakeSakeStore) Get(_ context.Context, id int64) (model.Sake, error) {
	s, ok := f[id]
	if !ok {
		return model.Sake{}, store.ErrNotFound
	}
	return s, nil
}

func (f fakeSakeStore) Create(_ context.Context, s model.Sake) (int64, error) {
	s.ID = int64(len(f) + 1)
	f[s.ID] = s
	return s.ID, nil
}

func (f fakeSakeStore) Update(_ context.Context, s model.Sake) error {
	f[s.ID] = s
	return nil
}

func (f fakeSakeStore) Delete(_ context.Context, id int64) error {
	if _, ok := f[id]; !ok {
		return store.ErrNotFound
	}
	delete(f, id)
	return nil
}

func TestSakeRoutes(t *testing.T) {
	tests := []struct {
		name, method, path string
		form               url.Values
		wantCode           int
		wantLocation       string
		wantBody           string
	}{
		{"トップ", "GET", "/", nil, 303, "/sakes", ""},
		{"一覧", "GET", "/sakes", nil, 200, "", "獺祭"},
		{"詳細", "GET", "/sakes/1", nil, 200, "", "&lt;b&gt;山口&lt;/b&gt;"},
		{"登録フォーム", "GET", "/sakes/new", nil, 200, "", `action="/sakes"`},
		{"編集フォーム", "GET", "/sakes/1/edit", nil, 200, "", `value="獺祭"`},
		{"登録", "POST", "/sakes", url.Values{"name": {"久保田"}}, 303, "/sakes/2", ""},
		{"登録の入力エラー", "POST", "/sakes", url.Values{"description": {"入力は残る"}}, 422, "", "入力は残る"},
		{"更新", "POST", "/sakes/1", url.Values{"name": {"獺祭 45"}}, 303, "/sakes/1", ""},
		{"更新の入力エラー", "POST", "/sakes/1", url.Values{"name": {""}}, 422, "", "名前を入力してください"},
		{"削除", "POST", "/sakes/1/delete", nil, 303, "/sakes", ""},
		{"存在しない ID の詳細", "GET", "/sakes/99", nil, 404, "", "ページが見つかりません"},
		{"存在しない ID の更新", "POST", "/sakes/99", url.Values{"name": {"x"}}, 404, "", ""},
		{"存在しない ID の削除", "POST", "/sakes/99/delete", nil, 404, "", ""},
		{"数値でない ID", "GET", "/sakes/abc", nil, 404, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fakeSakeStore{1: {ID: 1, Name: "獺祭", Description: "<b>山口</b>"}}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			rec := httptest.NewRecorder()

			newServer(handler.NewSakeHandler(fake)).ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body に %q がない:\n%s", tt.wantBody, rec.Body)
			}
		})
	}
}

func TestCrossSitePostIsRejected(t *testing.T) {
	fake := fakeSakeStore{1: {ID: 1, Name: "獺祭"}}
	req := httptest.NewRequest(http.MethodPost, "/sakes/1/delete", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()

	newServer(handler.NewSakeHandler(fake)).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
	if len(fake) != 1 {
		t.Error("他サイトからのリクエストで削除された")
	}
}
