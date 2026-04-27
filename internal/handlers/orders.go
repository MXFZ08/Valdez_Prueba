package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// --- ESTRUCTURAS DE RESPUESTA ---

type VentaResponse struct {
	OrderID           string    `json:"order_id"`
	PurchaseTimestamp time.Time `json:"purchase_timestamp"`
	Estado            string    `json:"estado"`
	CustomerID        string    `json:"customer_id"`
}

type TopProducto struct {
	ProductID    string  `json:"product_id"`
	Categoria    string  `json:"categoria"`
	TotalVentas  int     `json:"total_ventas"`
	IngresoTotal float64 `json:"ingreso_total"`
}

type VentasEstado struct {
	Estado      string  `json:"estado"`
	TotalVentas int     `json:"total_ventas"`
	MontoTotal  float64 `json:"monto_total"`
}

type DashboardStats struct {
	VentasDia      float64 `json:"ventas_dia"`
	TicketPromedio float64 `json:"ticket_promedio"`
	TopCategoria   string  `json:"top_categoria"`
	Variacion      float64 `json:"variacion"` 
}

type NewVentaRequest struct {
	CustomerID string  `json:"customer_id"`
	SellerID   string  `json:"seller_id"`
	ProductID  string  `json:"product_id"`
	Price      float64 `json:"price"`
	Freight    float64 `json:"freight_value"`
}

// --- HANDLERS ---

func HealthCheck(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats := db.Stats()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":         "alive",
			"db_connections": stats.OpenConnections,
		})
	}
}

func GetVentas(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		offset, _ := strconv.Atoi(q.Get("offset"))
		if limit <= 0 { limit = 10 }

		sqlBase := `
			SELECT DISTINCT o.order_id, o.purchase_timestamp, st.sigla, CAST(c.customer_unique_id AS TEXT)
			FROM orders o
			JOIN customers c ON o.customer_id = c.customer_id
			JOIN municipios m ON c.municipio_id = m.id
			JOIN estados st ON m.estado_id = st.id
			JOIN order_details od ON o.order_id = od.order_id
			JOIN products p ON od.product_id = p.product_id
			JOIN categorias cat ON p.categoria_id = cat.id
			WHERE ($1 = '' OR st.sigla = $1)
			  AND ($2 = '' OR o.purchase_timestamp::date = CAST($2 AS DATE))
			  AND ($3 = '' OR CAST(c.customer_unique_id AS TEXT) ILIKE $3)
			  AND ($6 = '' OR cat.nombre_categoria_en ILIKE $6)
			ORDER BY o.purchase_timestamp DESC
			LIMIT $4 OFFSET $5`

		rows, err := db.Query(sqlBase, q.Get("estado"), q.Get("inicio"), "%"+q.Get("cliente")+"%", limit, offset, "%"+q.Get("categoria")+"%")
		if err != nil { http.Error(w, err.Error(), 500); return }
		defer rows.Close()

		ventas := []VentaResponse{}
		for rows.Next() {
			var v VentaResponse
			rows.Scan(&v.OrderID, &v.PurchaseTimestamp, &v.Estado, &v.CustomerID)
			ventas = append(ventas, v)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ventas)
	}
}

func GetDashboardStats(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fecha := r.URL.Query().Get("inicio")
		var fechaParam interface{}
		if fecha != "" { fechaParam = fecha }

		var stats DashboardStats

		db.QueryRow(`
			SELECT COALESCE(SUM(price + freight_value), 0), COALESCE(AVG(price + freight_value), 0)
			FROM order_details od JOIN orders o ON o.order_id = od.order_id
			WHERE ($1::text IS NULL OR o.purchase_timestamp::date = $1::date)`, fechaParam).Scan(&stats.VentasDia, &stats.TicketPromedio)

		if fecha != "" {
			var ventasAyer float64
			db.QueryRow(`
				SELECT COALESCE(SUM(price + freight_value), 0)
				FROM order_details od JOIN orders o ON o.order_id = od.order_id
				WHERE o.purchase_timestamp::date = ($1::date - INTERVAL '1 day')`, fechaParam).Scan(&ventasAyer)
			if ventasAyer > 0 { stats.Variacion = ((stats.VentasDia - ventasAyer) / ventasAyer) * 100 }
		}

		db.QueryRow(`
			SELECT COALESCE(cat.nombre_categoria_en, 'N/A')
			FROM order_details od JOIN products p ON od.product_id = p.product_id
			JOIN categorias cat ON p.categoria_id = cat.id JOIN orders o ON od.order_id = o.order_id
			WHERE ($1::text IS NULL OR o.purchase_timestamp::date = $1::date)
			GROUP BY cat.nombre_categoria_en ORDER BY COUNT(*) DESC LIMIT 1`, fechaParam).Scan(&stats.TopCategoria)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}

func TopProductos(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("n"))
		if n <= 0 { n = 10 }

		query := `
			SELECT p.product_id, COALESCE(c.nombre_categoria_en, 'sin categoria'), 
			       COUNT(od.order_id) as total, SUM(od.price) as ingreso
			FROM order_details od
			JOIN products p ON od.product_id = p.product_id
			LEFT JOIN categorias c ON p.categoria_id = c.id
			GROUP BY p.product_id, c.nombre_categoria_en
			ORDER BY total DESC
			LIMIT $1`

		rows, err := db.Query(query, n)
		if err != nil { http.Error(w, "Error consultando top productos", 500); return }
		defer rows.Close()

		var results []TopProducto
		for rows.Next() {
			var tp TopProducto
			rows.Scan(&tp.ProductID, &tp.Categoria, &tp.TotalVentas, &tp.IngresoTotal)
			results = append(results, tp)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

func VentasPorEstado(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fecha := r.URL.Query().Get("inicio")
		var fechaParam interface{}
		if fecha != "" { fechaParam = fecha }

		query := `
			SELECT s.sigla, COUNT(o.order_id), SUM(od.price)
			FROM orders o
			JOIN order_details od ON o.order_id = od.order_id
			JOIN sellers sel ON od.seller_id = sel.seller_id
			JOIN municipios m ON sel.municipio_id = m.id
			JOIN estados s ON m.estado_id = s.id
			WHERE ($1::text IS NULL OR o.purchase_timestamp::date = $1::date)
			GROUP BY s.sigla ORDER BY SUM(od.price) DESC`

		rows, err := db.Query(query, fechaParam)
		if err != nil { http.Error(w, err.Error(), 500); return }
		defer rows.Close()

		var results []VentasEstado
		for rows.Next() {
			var ve VentasEstado
			rows.Scan(&ve.Estado, &ve.TotalVentas, &ve.MontoTotal)
			results = append(results, ve)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

func OpcionesPost(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c, s, p string
		db.QueryRow(`SELECT customer_id FROM customers LIMIT 1`).Scan(&c)
		db.QueryRow(`SELECT seller_id FROM sellers LIMIT 1`).Scan(&s)
		db.QueryRow(`SELECT product_id FROM products LIMIT 1`).Scan(&p)
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"customer_id": c,
			"seller_id": s,
			"product_id": p,
		})
	}
}

func CreateVenta(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req NewVentaRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de petición inválido", http.StatusBadRequest)
			return
		}

		tx, err := db.Begin()
		if err != nil { http.Error(w, "Error interno", 500); return }
		defer tx.Rollback()

		orderID := fmt.Sprintf("%032x", time.Now().UnixNano())

		_, err = tx.Exec(`INSERT INTO orders (order_id, customer_id, status_id, purchase_timestamp, approved_at) VALUES ($1, $2, 1, NOW(), NOW())`, orderID, req.CustomerID)
		if err != nil { http.Error(w, "Error: El cliente no existe en DB", 422); return }

		_, err = tx.Exec(`INSERT INTO order_details (order_id, order_item_id, product_id, seller_id, price, freight_value) VALUES ($1, 1, $2, $3, $4, $5)`, orderID, req.ProductID, req.SellerID, req.Price, req.Freight)
		if err != nil { http.Error(w, "Error: Producto o Vendedor no válido", 422); return }

		_, err = tx.Exec(`INSERT INTO order_payments_details (order_id, payment_sequential, payment_type_id, payment_installments, payment_value) VALUES ($1, 1, 1, 1, $2)`, orderID, req.Price + req.Freight)
		if err != nil { http.Error(w, "Error guardando detalles de pago", 422); return }

		if err := tx.Commit(); err != nil { http.Error(w, "Error al guardar venta", 500); return }

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"order_id": orderID, "status": "created"})
	}
}

func GetCategorias(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT DISTINCT nombre_categoria_en FROM categorias WHERE nombre_categoria_en IS NOT NULL AND nombre_categoria_en != '' ORDER BY nombre_categoria_en`)
		if err != nil { http.Error(w, err.Error(), 500); return }
		defer rows.Close()

		var categorias []string
		for rows.Next() {
			var cat string
			rows.Scan(&cat)
			categorias = append(categorias, cat)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(categorias)
	}
}