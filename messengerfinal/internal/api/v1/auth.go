package apiv1

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
)

const userIDKey = "userID"

type registerBody struct {
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Password string `json:"password"`
	Login    string `json:"login"`
}

func (h *handler) Auth(username, password string, c echo.Context) (bool, error) {
	id, ok, err := h.auth.Verify(username, password)
	if err != nil {
		c.Logger().Error(err)
		return false, echo.ErrInternalServerError
	}
	if !ok {
		return false, nil
	}
	c.Set(userIDKey, id)

	return true, nil
}
func (h *handler) Register(c echo.Context) error {
	var b registerBody
	if err := c.Bind(&b); err != nil {
		return err
	}

	err := h.auth.Register(b.Name, b.Surname, b.Login, b.Password)
	if err != nil {
		var databaseError *pq.Error

		// Уникальное ограничение PostgreSQL защищает логины от повторной регистрации.
		if errors.As(err, &databaseError) &&
			databaseError.Code == "23505" &&
			databaseError.Constraint == "messenger_accounts_login_key" {
			return c.String(http.StatusConflict, "Этот логин уже занят. Выберите другой.")
		}

		c.Logger().Error(err)
		return c.String(http.StatusInternalServerError, "Не удалось зарегистрировать аккаунт. Попробуйте ещё раз.")
	}
	return c.String(http.StatusOK, "Registration successful")
}
