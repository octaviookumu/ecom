package product

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/octaviookumu/ecom/types"
	"github.com/octaviookumu/ecom/utils"
)

type Handler struct {
	store types.ProductStore
}

func NewHandler(store types.ProductStore) *Handler {
	return &Handler{store: store}
}

func (h *Handler) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /api/v1/products", h.handleGetProduct)
	router.HandleFunc("POST /api/v1/products", h.handleCreateProduct)
}

func (h *Handler) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	products, err := h.store.GetProducts()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, products)
}

func (h *Handler) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	const maxUploadSize = 15 << 20 // 15 MiB

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid or too-large upload"))
		return
	}

	imageFile, _, err := r.FormFile("image")
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("image is required"))
		return
	}
	defer imageFile.Close()

	image, err := io.ReadAll(imageFile)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("could not read image"))
		return
	}

	price, err := strconv.ParseUint(r.FormValue("price"), 10, 64)
	if err != nil || price == 0 {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("price must be a positive integer"))
		return
	}

	quantity, err := strconv.ParseUint(r.FormValue("quantity"), 10, 32)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("quantity must be a non-negative integer"))
		return
	}

	payload := types.CreateProductPayload{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Image:       image,
		Price:       price,
		Quantity:    int(quantity),
	}

	if err := h.store.CreateProduct(payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("could not create product"))
		return
	}

	w.WriteHeader(http.StatusCreated)
}
