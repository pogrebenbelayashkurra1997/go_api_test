package main

import (
	"log"
	"net/http"
	"os"

	"go_api_test/database"
	"go_api_test/internal/handler"
	"go_api_test/internal/repository"
	"go_api_test/internal/service"
)

func main() {
	db := database.InitDB()
	deptRepo := repository.NewDepartmentRepository(db)
	empRepo := repository.NewEmployeeRepository(db)
	deptService := service.NewDepartmentService(deptRepo)
	empService := service.NewEmployeeService(empRepo, deptRepo)
	deptHandler := handler.NewDepartmentHandler(deptService)
	empHandler := handler.NewEmployeeHandler(empService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /departments/", deptHandler.Create)
	mux.HandleFunc("GET /departments/{id}", deptHandler.GetByID)
	mux.HandleFunc("PATCH /departments/{id}", deptHandler.Update)
	mux.HandleFunc("DELETE /departments/{id}", deptHandler.Delete)
	mux.HandleFunc("POST /departments/{id}/employees/", empHandler.Create)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("API is healthy"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	log.Printf("Server successfully started on port %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
