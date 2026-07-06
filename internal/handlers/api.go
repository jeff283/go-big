package handlers

import (
	"github.com/go-chi/chi"
	chimiddle "github.com/go-chi/chi/middleware"

	"github.com/jeff283/go-big/internal/middleware"
)

func Handler(r *chi.Mux) {

	// remove end slashes middlware `/`
	r.Use(chimiddle.StripSlashes)

	// /account
	r.Route("/account", func(router chi.Router) {

		// account route middlware
		router.Use(middleware.Authorization)

		// /account/coins
		router.Get("/coins", GetCoinBalance)
	})

}
