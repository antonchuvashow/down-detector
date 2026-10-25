package apiroute

import (
	"fmt"
	"net/url"

	"detector/internal/route/application/dto"
	"detector/internal/route/domain"
)

type CreateRequest struct {
	URL string `json:"url" binding:"required"`
}

func (r CreateRequest) Validate() error {
	return validateURL(r.URL)
}

func (r CreateRequest) ToCommand() routedto.AddCommand {
	u, _ := url.Parse(r.URL)
	return routedto.AddCommand{URL: *u}
}

type UpdateRequest struct {
	URL string `json:"url" binding:"required"`
}

func (r UpdateRequest) Validate() error {
	return validateURL(r.URL)
}

func validateURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("url is required")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return fmt.Errorf("url must be an absolute http or https URL with a hostname")
	}
	return nil
}

func (r UpdateRequest) ToCommand(id string) route.Route {
	u, _ := url.Parse(r.URL)
	return route.Route{URL: *u, ID: route.ID(id)}
}
