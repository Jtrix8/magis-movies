package movies

import (
	"flamingo.me/dingo"
	"flamingo.me/flamingo/v3/framework/web"

	"MagicMovies/src/movies/controllers"
)

type Module struct{}

func (m *Module) Configure(injector *dingo.Injector) {
	  web.BindRoutes(injector, new(routes))
}

type routes struct {
	MoviesController *interfaces.MoviesController
}

// Injects and binds controller to the MoviesController through the field of the routes struct
func (r *routes) Inject(controller *interfaces.MoviesController) *routes {
	r.MoviesController = controller
	return r
}

func (r *routes) Routes(registry *web.RouterRegistry) {
	registry.MustRoute("/movies", "movies")
	registry.HandleGet("movies", r.MoviesController.Movies)
}
