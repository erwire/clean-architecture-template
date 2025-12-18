package app

import (
	alink "marketplace/internal/adapter/link"
	aorder "marketplace/internal/adapter/order"
	apayment "marketplace/internal/adapter/payment"
	auser "marketplace/internal/adapter/user"
	"marketplace/internal/delivery/http"
	dpayment "marketplace/internal/delivery/http/payment"
	upayment "marketplace/internal/usecase/payment"

	"github.com/gofiber/fiber/v2"
)

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Start() error {
	paymentAdapter := apayment.NewInMemory()
	userChecker := auser.NewInMemoryChecker()
	orderChecker := aorder.NewInMemoryChecker()
	linkAdapter := alink.NewInMemory()

	paymentService := upayment.NewCreatePaymentService(userChecker, orderChecker, paymentAdapter, linkAdapter)
	paymentHandler := dpayment.NewHandler(paymentService)

	handler := http.NewHandler(paymentHandler)
	app := fiber.New()

	handler.Route(app)

	return app.Listen(":3000")
}
