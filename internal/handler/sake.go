package handler

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"recosake/internal/model"
)

// SakeStore は SakeHandler が必要とする DB 操作。実装は store.SakeStore。
type SakeStore interface {
	List(ctx context.Context) ([]model.Sake, error)
	Get(ctx context.Context, id int64) (model.Sake, error)
	Create(ctx context.Context, sake model.Sake) (int64, error)
	Update(ctx context.Context, sake model.Sake) error
	Delete(ctx context.Context, id int64) error
}

type SakeHandler struct {
	store SakeStore
}

func NewSakeHandler(store SakeStore) *SakeHandler {
	return &SakeHandler{store: store}
}

// Index は一覧を表示する。 GET /sakes
func (h *SakeHandler) Index(c *echo.Context) error {
	sakes, err := h.store.List(c.Request().Context())
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, "sakes/index", map[string]any{"Sakes": sakes})
}

// Show は詳細を表示する。 GET /sakes/:id
func (h *SakeHandler) Show(c *echo.Context) error {
	sake, err := h.find(c)
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, "sakes/show", map[string]any{"Sake": sake})
}

// New は登録フォームを表示する。 GET /sakes/new
func (h *SakeHandler) New(c *echo.Context) error {
	return render(c, http.StatusOK, "sakes/new", map[string]any{"Sake": model.Sake{}})
}

// Create は登録する。 POST /sakes
func (h *SakeHandler) Create(c *echo.Context) error {
	var sake model.Sake
	assignForm(c, &sake)
	if errs := sake.Validate(); len(errs) > 0 {
		return render(c, http.StatusUnprocessableEntity, "sakes/new", map[string]any{"Sake": sake, "Errors": errs})
	}

	id, err := h.store.Create(c.Request().Context(), sake)
	if err != nil {
		return err
	}
	return c.Redirect(http.StatusSeeOther, fmt.Sprintf("/sakes/%d", id))
}

// Edit は編集フォームを表示する。 GET /sakes/:id/edit
func (h *SakeHandler) Edit(c *echo.Context) error {
	sake, err := h.find(c)
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, "sakes/edit", map[string]any{"Sake": sake})
}

// Update は更新する。 POST /sakes/:id
func (h *SakeHandler) Update(c *echo.Context) error {
	sake, err := h.find(c)
	if err != nil {
		return err
	}
	assignForm(c, &sake)
	if errs := sake.Validate(); len(errs) > 0 {
		return render(c, http.StatusUnprocessableEntity, "sakes/edit", map[string]any{"Sake": sake, "Errors": errs})
	}

	if err := h.store.Update(c.Request().Context(), sake); err != nil {
		return err
	}
	return c.Redirect(http.StatusSeeOther, fmt.Sprintf("/sakes/%d", sake.ID))
}

// Delete は削除する。 POST /sakes/:id/delete
func (h *SakeHandler) Delete(c *echo.Context) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.store.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	return c.Redirect(http.StatusSeeOther, "/sakes")
}

func (h *SakeHandler) find(c *echo.Context) (model.Sake, error) {
	id, err := idParam(c)
	if err != nil {
		return model.Sake{}, err
	}
	return h.store.Get(c.Request().Context(), id)
}

// assignForm はフォームから変更してよい項目だけを代入する（Rails の strong parameters 相当）。
func assignForm(c *echo.Context, sake *model.Sake) {
	sake.Name = strings.TrimSpace(c.FormValue("name"))
	sake.Description = strings.TrimSpace(c.FormValue("description"))
}
