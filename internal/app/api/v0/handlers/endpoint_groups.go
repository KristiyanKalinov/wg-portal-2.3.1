package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-pkgz/routegroup"

	"github.com/h44z/wg-portal/internal/app/api/core/request"
	"github.com/h44z/wg-portal/internal/app/api/core/respond"
	"github.com/h44z/wg-portal/internal/app/api/v0/model"
	"github.com/h44z/wg-portal/internal/config"
	"github.com/h44z/wg-portal/internal/domain"
)

type GroupService interface {
	// GetAllGroups returns all groups.
	GetAllGroups(ctx context.Context) ([]domain.Group, error)
	// GetGroup returns the group with the given name.
	GetGroup(ctx context.Context, name string) (*domain.Group, error)
	// CreateGroup creates a new group.
	CreateGroup(ctx context.Context, group *domain.Group) (*domain.Group, error)
	// UpdateGroup updates the group with the given name.
	UpdateGroup(ctx context.Context, currentName string, group *domain.Group) (*domain.Group, error)
	// DeleteGroup deletes the group with the given name.
	DeleteGroup(ctx context.Context, name string) error
}

type GroupEndpoint struct {
	cfg           *config.Config
	groupService  GroupService
	authenticator Authenticator
	validator     Validator
}

func NewGroupEndpoint(
	cfg *config.Config,
	authenticator Authenticator,
	validator Validator,
	groupService GroupService,
) GroupEndpoint {
	return GroupEndpoint{
		cfg:           cfg,
		groupService:  groupService,
		authenticator: authenticator,
		validator:     validator,
	}
}

func (e GroupEndpoint) GetName() string {
	return "GroupEndpoint"
}

func (e GroupEndpoint) RegisterRoutes(g *routegroup.Bundle) {
	apiGroup := g.Mount("/group")
	apiGroup.Use(e.authenticator.LoggedIn())
	apiGroup.Use(e.authenticator.LoggedIn(ScopeAdmin))

	apiGroup.HandleFunc("GET /all", e.handleAllGet())
	apiGroup.HandleFunc("GET /{id}", e.handleSingleGet())
	apiGroup.HandleFunc("POST /new", e.handleCreatePost())
	apiGroup.HandleFunc("PUT /{id}", e.handleUpdatePut())
	apiGroup.HandleFunc("DELETE /{id}", e.handleDelete())
}

func parseGroupError(err error) (int, model.Error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, domain.ErrNoPermission):
		code = http.StatusForbidden
	case errors.Is(err, domain.ErrDuplicateEntry):
		code = http.StatusConflict
	case errors.Is(err, domain.ErrInvalidData):
		code = http.StatusBadRequest
	}

	return code, model.Error{Code: code, Message: err.Error()}
}

// handleAllGet returns all group records.
//
// @ID groups_handleAllGet
// @Tags Group
// @Summary Get all group records.
// @Produce json
// @Success 200 {object} []model.Group
// @Failure 500 {object} model.Error
// @Router /group/all [get]
func (e GroupEndpoint) handleAllGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		groups, err := e.groupService.GetAllGroups(r.Context())
		if err != nil {
			code, resp := parseGroupError(err)
			respond.JSON(w, code, resp)
			return
		}

		respond.JSON(w, http.StatusOK, model.NewGroups(groups))
	}
}

// handleSingleGet returns a single group record.
//
// @ID groups_handleSingleGet
// @Tags Group
// @Summary Get a single group record.
// @Produce json
// @Param id path string true "The group name (base64url encoded)"
// @Success 200 {object} model.Group
// @Failure 400 {object} model.Error
// @Failure 404 {object} model.Error
// @Failure 500 {object} model.Error
// @Router /group/{id} [get]
func (e GroupEndpoint) handleSingleGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := Base64UrlDecode(request.Path(r, "id"))
		if name == "" {
			respond.JSON(w, http.StatusBadRequest,
				model.Error{Code: http.StatusBadRequest, Message: "missing group id"})
			return
		}

		group, err := e.groupService.GetGroup(r.Context(), name)
		if err != nil {
			code, resp := parseGroupError(err)
			respond.JSON(w, code, resp)
			return
		}

		respond.JSON(w, http.StatusOK, model.NewGroup(group))
	}
}

// handleCreatePost creates a new group record.
//
// @ID groups_handleCreatePost
// @Tags Group
// @Summary Create a new group record.
// @Produce json
// @Param request body model.Group true "The group data"
// @Success 200 {object} model.Group
// @Failure 400 {object} model.Error
// @Failure 409 {object} model.Error
// @Failure 500 {object} model.Error
// @Router /group/new [post]
func (e GroupEndpoint) handleCreatePost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var g model.Group
		if err := request.BodyJson(r, &g); err != nil {
			respond.JSON(w, http.StatusBadRequest, model.Error{Code: http.StatusBadRequest, Message: err.Error()})
			return
		}
		if err := e.validator.Struct(g); err != nil {
			respond.JSON(w, http.StatusBadRequest, model.Error{Code: http.StatusBadRequest, Message: err.Error()})
			return
		}

		group, err := e.groupService.CreateGroup(r.Context(), model.NewDomainGroup(&g))
		if err != nil {
			code, resp := parseGroupError(err)
			respond.JSON(w, code, resp)
			return
		}

		respond.JSON(w, http.StatusOK, model.NewGroup(group))
	}
}

// handleUpdatePut updates an existing group record.
//
// @ID groups_handleUpdatePut
// @Tags Group
// @Summary Update the given group record.
// @Produce json
// @Param id path string true "The current group name (base64url encoded)"
// @Param request body model.Group true "The group data"
// @Success 200 {object} model.Group
// @Failure 400 {object} model.Error
// @Failure 404 {object} model.Error
// @Failure 409 {object} model.Error
// @Failure 500 {object} model.Error
// @Router /group/{id} [put]
func (e GroupEndpoint) handleUpdatePut() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		currentName := Base64UrlDecode(request.Path(r, "id"))
		if currentName == "" {
			respond.JSON(w, http.StatusBadRequest,
				model.Error{Code: http.StatusBadRequest, Message: "missing group id"})
			return
		}

		var g model.Group
		if err := request.BodyJson(r, &g); err != nil {
			respond.JSON(w, http.StatusBadRequest, model.Error{Code: http.StatusBadRequest, Message: err.Error()})
			return
		}
		if err := e.validator.Struct(g); err != nil {
			respond.JSON(w, http.StatusBadRequest, model.Error{Code: http.StatusBadRequest, Message: err.Error()})
			return
		}

		group, err := e.groupService.UpdateGroup(r.Context(), currentName, model.NewDomainGroup(&g))
		if err != nil {
			code, resp := parseGroupError(err)
			respond.JSON(w, code, resp)
			return
		}

		respond.JSON(w, http.StatusOK, model.NewGroup(group))
	}
}

// handleDelete deletes a group record.
//
// @ID groups_handleDelete
// @Tags Group
// @Summary Delete the given group record.
// @Produce json
// @Param id path string true "The group name (base64url encoded)"
// @Success 204 "No content if deletion was successful"
// @Failure 400 {object} model.Error
// @Failure 404 {object} model.Error
// @Failure 500 {object} model.Error
// @Router /group/{id} [delete]
func (e GroupEndpoint) handleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := Base64UrlDecode(request.Path(r, "id"))
		if name == "" {
			respond.JSON(w, http.StatusBadRequest,
				model.Error{Code: http.StatusBadRequest, Message: "missing group id"})
			return
		}

		if err := e.groupService.DeleteGroup(r.Context(), name); err != nil {
			code, resp := parseGroupError(err)
			respond.JSON(w, code, resp)
			return
		}

		respond.Status(w, http.StatusNoContent)
	}
}
