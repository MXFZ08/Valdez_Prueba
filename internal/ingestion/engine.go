package ingestion

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"sync"
)

func StartIngestion(workerCount int, db *sql.DB) { 
	jobs := make(chan string, 50)
	var wg sync.WaitGroup

	// Lanzamos los workers pasándoles la conexión a la DB
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, &wg, db) 
	}

	files, err := os.ReadDir("./data_parquet")
	if err != nil {
		log.Fatalf("Error leyendo carpeta: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".parquet" {
			jobs <- filepath.Join("./data_parquet", file.Name())
		}
	}

	close(jobs)
	wg.Wait()
}

// El trabajador ahora también recibe la DB para poder usarla en processFile
func worker(id int, jobs <-chan string, wg *sync.WaitGroup, db *sql.DB) {
	defer wg.Done()
	for path := range jobs {
		log.Printf("Worker [%d] procesando archivo: %s\n", id, path)
		
		// Llamamos a la función que procesa el Parquet (que ya escribimos)
		err := processFile(db, path) 
		if err != nil {
			log.Printf("Worker [%d] Error en archivo %s: %v", id, path, err)
		}
	}
}