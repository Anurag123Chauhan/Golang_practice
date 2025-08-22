package main

import (
	"net/http"
	"strconv"

	"github.com/Anurag123Chauhan/goPractice/internal/store"
	"github.com/Anurag123Chauhan/goPractice/internal/validator"
	"github.com/go-chi/chi/v5"
)

type CreatePostPayload struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	// Handler logic for creating a post
	var payload CreatePostPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()
	validator.ValidatePostPayload(v, payload.Title, payload.Content, payload.Tags)
	if !v.Valid() {
		app.validationResponse(w, r, v)
		return
	}
	post := &store.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,
		UserId:  1,
	}
	// Assuming UserId is set to 1 for demonstration purposes
	ctx := r.Context()

	if err := app.store.Posts.Create(ctx, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := writeJSON(w, http.StatusCreated, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getPostHandler(w http.ResponseWriter, r *http.Request) {
	IDparam := chi.URLParam(r, "postID")

	postID, err := strconv.ParseInt(IDparam, 10, 64)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()

	post, err := app.store.Posts.GetByID(ctx, int64(postID))
	if err != nil {
		switch {
		case err == store.ErrRecordNotFound:
			app.notFoundResponse(w, r)
			return
		default:
			app.internalServerError(w, r, err)
			return
		}
	}

	if err := writeJSON(w, http.StatusOK, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
