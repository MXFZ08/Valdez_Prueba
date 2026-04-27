package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	// El guion bajo es porque solo necesitamos los efectos secundarios (el driver)
	_ "github.com/lib/pq"
)

// Connect inicializa el pool de conexiones a Postgres
func Connect() (*sql.DB, error) {
	// Obtenemos el DSN de las variables de entorno (configurado en docker-compose)
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		return nil, fmt.Errorf("la variable de entorno DB_URL no esta definida")
	}

	// sql.Open no abre la conexion inmediatamente, solo valida el DSN
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// --- CONFIGURACIÓN DE HARDWARE (Punto 3.4 de la prueba) ---
	
	// MaxOpenConns: Cuantas conexiones simultaneas permitimos.
	// Debido a nuestro procesador Ryzen (12 hilos) colocamos ese máximo
	db.SetMaxOpenConns(25)

	// MaxIdleConns: Cuantas conexiones "en espera" mantenemos abiertas.
	db.SetMaxIdleConns(10)

	// ConnMaxLifetime: Tiempo maximo de vida de una conexion para evitar fugas.
	db.SetConnMaxLifetime(5 * time.Minute)

	// Ping verifica si la conexion realmente funciona
	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar a la DB: %v", err)
	}

	log.Println("Pool de conexiones a PostgreSQL inicializado con éxito")
	return db, nil
}