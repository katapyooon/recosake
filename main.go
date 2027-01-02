package main

import (
	"context"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"recosake/internal/handler"
	"recosake/internal/store"
	"recosake/views"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(getenv("DATABASE_URL", "postgres://localhost:5432/recosake_development?sslmode=disable"))
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	e := newServer(handler.NewSakeHandler(store.NewSakeStore(db)))

	sc := echo.StartConfig{Address: getenv("ADDR", ":1323")}
	if err := sc.Start(ctx, e); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newServer はミドルウェアとルーティングを組み立てる。
// リソースを増やすときは、引数にハンドラーを足してここにルートを追加する。
func newServer(sakes *handler.SakeHandler) *echo.Echo {
	e := echo.New()
	e.Renderer = &echo.TemplateRenderer{
		Template: template.Must(template.ParseFS(views.FS, "*/*.html")),
	}
	e.HTTPErrorHandler = handler.HTTPError

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CSRFWithConfig(middleware.CSRFConfig{
		TokenLookup:    "form:_csrf",
		CookiePath:     "/",
		CookieHTTPOnly: true,
		CookieSameSite: http.SameSiteLaxMode,
	}))

	e.GET("/", func(c *echo.Context) error {
		return c.Redirect(http.StatusSeeOther, "/sakes")
	})

	e.GET("/sakes", sakes.Index)
	e.GET("/sakes/new", sakes.New)
	e.POST("/sakes", sakes.Create)
	e.GET("/sakes/:id", sakes.Show)
	e.GET("/sakes/:id/edit", sakes.Edit)
	// HTML フォームは PUT/DELETE を送れないため POST で代用する
	e.POST("/sakes/:id", sakes.Update)
	e.POST("/sakes/:id/delete", sakes.Delete)

	return e
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
