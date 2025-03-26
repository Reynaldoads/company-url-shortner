package handlers

import (
	"encoding/json"
	"github.com/SelecaoGlobocom/reynaldo-silva/dto"
	"github.com/SelecaoGlobocom/reynaldo-silva/services"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"net/http"
)

type Handler struct {
	Service *services.Service
}

func NewHandler(service *services.Service) *Handler {
	return &Handler{
		Service: service,
	}
}

// CreateEntry godoc
// @Summary      Cria um novo encurtador de URL
// @Description  Cria uma nova URL encurtada
// @Tags         entry
// @Accept       json
// @Produce      json
// @Param        entry body dto.CreatedEntryResponse true "Nova URL encurtada"
// @Success      201  {object}  models.Entry
// @Failure      400  {object}  string
// @Router       /api/entry [post]
func (h *Handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateEntry

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "failed to decode json body", http.StatusUnprocessableEntity)
		return
	}

	defer func() {
		if err := r.Body.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close request body")
		}
	}()

	if err := request.Validate(); err != nil {
		http.Error(w, "failed to validate request content", http.StatusBadRequest)
		return
	}

	entry, err := h.Service.CreateNewEntry(request.LongURL)

	if err != nil {
		log.Error().Err(err).Msg("error")
		http.Error(w, "failed to create entry", http.StatusInternalServerError)
		return
	}

	response := dto.CreatedEntryResponse{
		ShortURLKey: entry.ShortURLKey,
		ID:          entry.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(&response); err != nil {
		http.Error(w, "failed to encode response into json", http.StatusInternalServerError)
		return
	}

}

// FindOneByShortKey godoc
// @Summary      Busca uma URL encurtada
// @Description  Retorna uma URL encurtada específica com base no shortURLKey
// @Tags         entry
// @Produce      json
// @Param        key path string true "Chave da URL encurtada"
// @Success      200  {object}  dto.GetEntry
// @Failure      500  {object}  string
// @Router       /api/entry/{key} [get]
func (h *Handler) FindOneByShortKey(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")

	entry, err := h.Service.LookupByShortKey(key)
	if err != nil {
		log.Error().Err(err).Msg("error")
		http.Error(w, "failed to retrieve entry by key", http.StatusInternalServerError)
		return
	}

	res := dto.GetEntry{
		ID:          entry.ID,
		ShortURLKey: entry.ShortURLKey,
		LongURL:     entry.LongURL,
		Accesses:    entry.Accesses,
		LastAccess:  entry.LastAccess,
		CreatedAt:   entry.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(&res); err != nil {
		http.Error(w, "failed to encode response into json", http.StatusInternalServerError)
		return
	}
}

// RedirectURL godoc
// @Summary      Redireciona uma URL encurtada
// @Description  Redireciona para a URL original com base no shortURLKey e atualiza os acessos
// @Tags         entry
// @Param        key path string true "Chave da URL encurtada"
// @Success      302  {string}  string "Redirect"
// @Failure      500  {object}  string
// @Router       /api/entry/{key}/redirect [get]
func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	entry, err := h.Service.LookupByShortKeyAndUpdateAccess(key)
	if err != nil {
		http.Error(w, "failed to recover or update entry", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, entry.LongURL, http.StatusFound)
}

// CountEntries godoc
// @Summary      Conta o total de URLs cadastradas
// @Description  Retorna o número total de URLs encurtadas existentes
// @Tags         entry
// @Produce      json
// @Success      200  {object}  map[string]int64
// @Failure      500  {object}  string
// @Router       /api/entry/count [get]
func (h *Handler) CountEntries(w http.ResponseWriter, _ *http.Request) {
	entriesLength, err := h.Service.CountEntry()
	if err != nil {
		log.Error().Err(err).Msg("failed to recover number of entries")
		http.Error(w, "failed to recover number of entries", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]int64{"count": entriesLength}); err != nil {
		log.Error().Err(err).Msg("could not encode count response")
		http.Error(w, "could not count entries", http.StatusInternalServerError)
	}
}

// DeleteEntry godoc
// @Summary      Deleta uma URL encurtada
// @Description  Remove uma entrada existente com base no shortURLKey
// @Tags         entry
// @Param        key path string true "Chave da URL encurtada"
// @Success      204  {string}  string "No Content"
// @Failure      500  {object}  string
// @Router       /api/entry/{key} [delete]
func (h *Handler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if err := h.Service.DeleteEntry(key); err != nil {
		log.Error().Err(err).Msg("failed to delete entry")
		http.Error(w, "failed to delete entry", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) LimitRequestsByIP(w http.ResponseWriter, r *http.Request) {
	msg := `{
		"error": "Too many requests",
		"message": "You've exceeded the rate limit of 60 requests per minute. Try again in 60 seconds."
	}`

	http.Error(w, msg, http.StatusTooManyRequests)
}

// MostAccessedURLs godoc
// @Summary      Get most accessed URLs Pega as URLs mais acessadas
// @Description  Retorna a lista de URLs com maiores contagens de acesso
// @Tags         urls
// @Produce      json
// @Success      200  {array}   models.Entry
// @Failure      500  {object}  string
// @Router       /api/entry/most-accessed [get]
func (h *Handler) MostAccessedURLs(w http.ResponseWriter, r *http.Request) {
	entries, err := h.Service.MostAccessedURLs()
	if err != nil {
		log.Error().Err(err).Msg("Unable to fetch most accessed URLs")
		http.Error(w, "Unable to fetch most accessed URLs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}
