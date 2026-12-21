package apiv1

import (
	"encoding/json"
	"net/http"
	"path/filepath"

	"github.com/HalvaPovidlo/messenger/internal/pkg/message"
	"github.com/HalvaPovidlo/messenger/internal/pkg/user"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type userService interface {
	Users() ([]user.User, error)
}

type authService interface {
	Verify(login, password string) (uuid.UUID, bool, error)
	Register(name, surname, login, password string) error
}

// внутренняя логика обработки сообщений
type messageService interface {
	Message(from, to uuid.UUID, msg string) error
	History(person1, person2 uuid.UUID) ([]message.Message, error)
}

// распаковщик http сообщений
type handler struct {
	messages messageService
	auth     authService
	user     userService
}

func NewHandler(messages messageService, auth authService, user userService) *handler {
	return &handler{
		user:     user,
		messages: messages,
		auth:     auth,
	}
}

func (h *handler) Run(addr, webRoot string) error {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("X-Backend", addr)
			return next(c)
		}
	})
	e.POST("/registration", h.Register)                                 // регистрирует пользователя
	e.POST("/msg/:to", h.PersonalMessage, middleware.BasicAuth(h.Auth)) // принимает сообщение в личный чут
	e.GET("/msg/:to", h.PersonalHistory, middleware.BasicAuth(h.Auth))  // возвращает историю личного чата
	e.GET("/users", h.Users)

	if webRoot != "" {
		index := filepath.Join(webRoot, "index.html")
		for _, path := range []string{"/", "/login", "/register", "/test"} {
			e.File(path, index)
		}
		e.Static("/assets", filepath.Join(webRoot, "assets"))
	}

	return e.Start(addr)
}

type usersOut struct {
	Users []user.User `json:"users"`
}

func (h *handler) Users(c echo.Context) error {
	users, err := h.user.Users()
	if err != nil {
		return c.String(http.StatusInternalServerError, "InternalServerError")
	}
	var out usersOut
	out.Users = users
	_, err = json.Marshal(out)
	if err != nil {
		return c.String(http.StatusInternalServerError, "InternalServerError")
	}
	return c.JSON(http.StatusOK, out)

}
