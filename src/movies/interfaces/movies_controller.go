package interfaces

import (
	"context"

	"flamingo.me/flamingo/v3/framework/web"
)

type MoviesController struct {
	responder *web.Responder
}

func (c *MoviesController) Inject(responder *web.Responder) *MoviesController {
	c.responder = responder
	return c
}

func (c *MoviesController) Movies(ctx context.Context, r *web.Request) web.Result {
	return c.responder.Render("movies", nil)
}