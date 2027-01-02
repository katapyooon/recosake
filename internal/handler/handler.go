// Package handler は HTTP リクエストの処理を担当する。
package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"recosake/internal/store"
)

// render は全ページ共通の値（CSRF トークン）を加えてテンプレートを描画する。
func render(c *echo.Context, code int, name string, data map[string]any) error {
	data["CSRF"] = c.Get("csrf")
	return c.Render(code, name, data)
}

// idParam は :id を読み取る。数値でない ID のページは存在しないので 404 にする。
func idParam(c *echo.Context) (int64, error) {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return 0, echo.ErrNotFound.Wrap(err)
	}
	return id, nil
}

// HTTPError はハンドラーやミドルウェアが返したエラーをエラーページとして表示する。
// エラーの詳細は RequestLogger がログに残すので、画面には出さない。
func HTTPError(c *echo.Context, err error) {
	if errors.Is(err, store.ErrNotFound) {
		err = echo.ErrNotFound.Wrap(err)
	}
	resp, code := echo.ResolveResponseStatus(c.Response(), err)
	if resp != nil && resp.Committed {
		return
	}

	message := "エラーが発生しました"
	switch {
	case code == http.StatusNotFound:
		message = "ページが見つかりません"
	case code < http.StatusInternalServerError:
		message = "リクエストを処理できませんでした"
	}

	if c.Request().Method == http.MethodHead {
		err = c.NoContent(code)
	} else {
		err = render(c, code, "errors/show", map[string]any{"Code": code, "Message": message})
	}
	if err != nil {
		c.Logger().Error("failed to send error page", "error", err)
	}
}
