package ingestion

import (
	"database/sql"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"valdez-baluarte/internal/models"

	"github.com/parquet-go/parquet-go"
)

// statusMap sincronizado con los IDs del Seeder de Python
var statusMap = map[string]int{
	"delivered":   1,
	"shipped":     2,
	"processing":  3,
	"canceled":    4,
	"invoiced":    5,
	"unavailable": 6,
	"created":     7,
	"approved":    8,
}

func parseOlistTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" || s == "None" || s == "0" {
		return nil
	}

	// CASO 1: Si el dato es un número (Unix Timestamp en nanosegundos)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		t := time.Unix(0, n)
		return &t
	}

	// CASO 2: Si el dato es texto legible
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.000000",
		"2006-01-02",
	}

	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return &t
		}
	}

	return nil
}

func processFile(db *sql.DB, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := parquet.NewReader(file, parquet.SchemaOf(models.BranchOrder{}))
	defer reader.Close()

	const batchSize = 1000
	batch := make([]models.BranchOrder, 0, batchSize)
	rowsRead := 0

	for {
		var row models.BranchOrder
		err := reader.Read(&row)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			log.Printf("Error de lectura Parquet en %s: %v", filePath, err)
			return err
		}

		batch = append(batch, row)
		rowsRead++

		if len(batch) >= batchSize {
			saveBatch(db, batch) // Procesamos el batch
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		saveBatch(db, batch)
	}

	log.Printf("Finalizado %s: %d filas procesadas", filePath, rowsRead)
	return nil
}

func saveBatch(db *sql.DB, orders []models.BranchOrder) error {
	// Iniciamos la transacción para este batch
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// Si algo falla catastróficamente, se hace Rollback. 
	// Si todo sale bien, el Commit al final lo hará efectivo.
	defer tx.Rollback()

	orderStmt, _ := tx.Prepare(`
		INSERT INTO orders (order_id, customer_id, status_id, purchase_timestamp, approved_at, delivered_carrier_date, delivered_customer_date, estimated_delivery_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (order_id) DO NOTHING;`)
	
	detailStmt, _ := tx.Prepare(`
		INSERT INTO order_details (order_id, order_item_id, product_id, seller_id, shipping_limit_date, price, freight_value)
		VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (order_id, order_item_id) DO NOTHING;`)

	paymentStmt, _ := tx.Prepare(`
		INSERT INTO order_payments_details (order_id, payment_sequential, payment_type_id, payment_installments, payment_value)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (order_id, payment_sequential) DO NOTHING;`)

	defer orderStmt.Close()
	defer detailStmt.Close()
	defer paymentStmt.Close()

	itemCounter := make(map[string]int)

	for _, o := range orders {
		pTime := parseOlistTime(o.PurchaseTimestamp)
		if pTime == nil {
			continue 
		}

		sID := statusMap[o.OrderStatus]
		if sID == 0 { sID = 1 }

		// Inserción de Orden
		_, err = orderStmt.Exec(o.OrderID, o.CustomerID, sID, pTime, parseOlistTime(o.ApprovedAtValue()), parseOlistTime(o.CarrierDateValue()), parseOlistTime(o.CustomerDateValue()), parseOlistTime(o.EstimatedDeliveryDate))
		if err != nil {
			continue // Si falla una orden por FK, seguimos con la siguiente para no romper la transacción
		}

		// Inserción de Detalle
		itemCounter[o.OrderID]++
		seq := itemCounter[o.OrderID]
		_, err = detailStmt.Exec(o.OrderID, seq, o.ProductID, o.SellerID, parseOlistTime(o.ShippingLimitDate), o.Price, o.FreightValue)
		if err != nil {
			continue 
		}

		// Inserción de Pago
		if seq == 1 {
			paymentStmt.Exec(o.OrderID, 1, 1, 1, o.Price+o.FreightValue)
		}
	}

	return tx.Commit()
}