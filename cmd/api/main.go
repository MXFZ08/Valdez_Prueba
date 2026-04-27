package main

import (
	"log"
	"net/http"
	"valdez-baluarte/internal/database"
	"valdez-baluarte/internal/handlers"
	"valdez-baluarte/internal/ingestion"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	log.Println("Iniciando Sistema Valdez Baluarte...")

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Error crítico: %v", err)
	}
	defer db.Close()

	// Ingesta en segundo plano
	go ingestion.StartIngestion(12, db)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// --- RUTAS SINCRONIZADAS CON ORDERS.GO ---
	r.Get("/health", handlers.HealthCheck(db))
	r.Get("/dashboard/stats", handlers.GetDashboardStats(db)) 
	r.Get("/categorias", handlers.GetCategorias(db))

	r.Route("/ventas", func(r chi.Router) {
		r.Get("/", handlers.GetVentas(db))
		r.Get("/top-productos", handlers.TopProductos(db))
		r.Get("/por-estado", handlers.VentasPorEstado(db))
		r.Get("/opciones-post", handlers.OpcionesPost(db))
		r.Post("/", handlers.CreateVenta(db))
	})

	log.Println("API escuchando en http://localhost:8080")
	http.ListenAndServe(":8080", r)
}