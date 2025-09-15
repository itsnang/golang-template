#!/bin/bash

MODULE_NAME=$1
MODULE_DIR="../src/modules/$MODULE_NAME"

if [ -z "$MODULE_NAME" ]; then
  echo "Module name is required"
  echo "Usage: ./scripts/gen-module.sh <module-name>"
  exit 1
fi

to_pascal_case() {
  input="$1"
  echo "$input" | awk -F '[-_ ]+' '{ for (i = 1; i <= NF; ++i) printf toupper(substr($i, 1, 1)) tolower(substr($i, 2)) }'
}

PASCAL_CASE_NAME=$(to_pascal_case "$MODULE_NAME")
mkdir -p "$MODULE_DIR"

cat <<EOF > "$MODULE_DIR/repository.go"
package $MODULE_NAME


type Repository interface {
	FindAll() ([]*$PASCAL_CASE_NAME, error)
}

type InMemoryRepository struct {
	data map[string]*$PASCAL_CASE_NAME
}

func NewInMemoryRepository() Repository {
	return &InMemoryRepository{
		data: map[string]*$PASCAL_CASE_NAME{
			"1": {Message: "Hello world"},
		},
	}
}

func (r *InMemoryRepository) FindAll() ([]*$PASCAL_CASE_NAME, error) {
	datas := make([]*$PASCAL_CASE_NAME, 0, len(r.data))
	for _, d := range r.data {
		datas = append(datas, d)
	}
	return datas, nil
}
EOF

cat <<EOF > "$MODULE_DIR/service.go"
package $MODULE_NAME

type Service interface {
	GetAll() ([]*$PASCAL_CASE_NAME, error)
}

type repository struct {
	repo Repository
}

func InitializedService(r Repository) Service {
	return &repository{repo: r}
}

func (s *repository) GetAll() ([]*$PASCAL_CASE_NAME, error) {
	return s.repo.FindAll()
}

EOF

cat <<EOF > "$MODULE_DIR/model.go"
package $MODULE_NAME

type $PASCAL_CASE_NAME struct {
	Message string \`json:"message"\`
}

EOF

cat <<EOF > "$MODULE_DIR/handler.go"
package $MODULE_NAME

import (
	response "go-api/src/pkg/api-response"
	"net/http"
)

type Handler struct {
	service Service
}

func InitializedHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetAll()

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	response.Success(w, data)
}
EOF

cat <<EOF > "$MODULE_DIR/route.go"
package $MODULE_NAME

import "github.com/gorilla/mux"

type App struct {
	Router *mux.Router
}

func (handler *Handler) RegisterRoute(r *mux.Router) *App {
	r.HandleFunc("/$MODULE_NAME", handler.GetAll).Methods("GET")
	return &App{Router: r}
}
EOF

cat <<EOF > "$MODULE_DIR/wire.go"
package $MODULE_NAME

import "github.com/google/wire"

var InitializedModule = wire.NewSet(
	NewInMemoryRepository,
	InitializedService,
	InitializedHandler,
)

EOF

echo "Module '$MODULE_NAME' created successfully at $MODULE_DIR"
