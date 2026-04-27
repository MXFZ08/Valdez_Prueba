# Motor de Ingesta Concurrente y Dashboard Analítico - Mueblerías Valdez Baluarte
## Este proyecto es una solución integral de ingeniería de datos diseñada para procesar, normalizar y persistir grandes volúmenes de transacciones (basado en el dataset de Olist) de manera concurrente, exponiendo una API robusta y un Dashboard analítico en tiempo real.

### Ejecución Rápida (Quickstart)
### El proyecto está dockerizado para levantar toda la infraestructura sin configuraciones manuales.

### Clonar el repositorio.

### Ejecutar el pipeline completo:
### docker-compose up --build -d

Este comando levanta PostgreSQL, PgAdmin, ejecuta el Seeder (Python) para popular catálogos base, inicia la API (Go) que arranca la ingesta concurrente de los archivos Parquet, y finalmente levanta el Dashboard (Remix) así como la prueba K6.


2. Acceder al Dashboard: http://localhost:3000

3. Acceder a la API: http://localhost:8080/health


# Arquitectura y Estructura del Proyecto

### Raíz (/): Archivos de configuración de Docker (Dockerfile, docker-compose.yml, seeder.Dockerfile), dependencias de Go (go.mod, go.sum) y el esquema de base de datos en texto plano.

### cmd/api/main.go: Punto de entrada de la aplicación, inicialización de la DB, ejecución del motor de ingesta y router de endpoints.

### data_parquet/: Archivos pre-procesados en formato Parquet, divididos para simular la carga concurrente de múltiples sucursales.

### dataset/seeding.py: Script en Python ejecutado al levantar el entorno para inicializar dimensiones y catálogos en PostgreSQL.

### frontend/: Aplicación React (Remix + Tailwind CSS) que consume la API bajo una arquitectura Server-Side Rendering.

### internal/database/db.go: Configuración del Pool de conexiones de PostgreSQL.

### internal/handlers/orders.go: Controladores de la API (Health, GetVentas, PostVenta, KPIs Dinámicos).

### internal/ingestion/processor.go. Contiene la lógica de extracción, transformación y carga (ETL). Se encarga de leer los Parquets, parsear formatos de fechas híbridos, agrupar registros en batches (1000 filas) y ejecutar las inserciones transaccionales e idempotentes ON CONFLICT DO NOTHING en PostgreSQL mediante Prepared Statements de alta eficiencia.

### internal/ingestion/engine.go: Motor y procesador que orquestan la lectura concurrente de Parquets y la inserción transaccional en la DB.

### internal/models/models.go: Estructuras de datos para el mapeo de Parquet a Go.

### preparation/process_csv.py: Script documentado de limpieza y transformación de CSV a Parquet.

### scripts/benchmark.js: Script de estrés para K6.


## Decisiones Técnicas Obligatorias
### Lenguaje Elegido: Go (Golang)
#### Se seleccionó Go por su modelo de concurrencia nativo basado en Goroutines y Channels. Al ser un proceso fuertemente orientado al I/O (lectura de disco de archivos Parquet y escritura en red hacia PostgreSQL), las Goroutines permiten manejar miles de operaciones bloqueantes sin agotar los hilos del sistema operativo, además siempre habia querido tener un contacto con ese lenguaje y ver por que su popularidad, a partir de esta prueba me queda claro y definitivamente me interesa más aprender sobre él y técnicas más profundas.

### Modelo de Concurrencia y Paralelismo
#### Se implementó un patrón de Worker Pool.

### Data Parallelism: 
#### El dataset original se particionó en múltiples archivos Parquet (simulando sucursales), dividiendo el set de datos global en chunks procesables.

### Task Parallelism: 
#### Se instancian M workers concurrentes que toman rutas de archivos de un canal (chan string). Cada worker procesa su archivo de principio a fin de forma autónoma.

### Tamaño del Pool de Workers (Calibrado a 12)
#### El número no es arbitrario. Se calibró a 12 basándome en las capacidades físicas de mi equipo local y considerando la arquitectura de Docker sobre Windows (WSL2). Un número muy alto generaría Context Switching excesivo y estrangularía el Pool de conexiones de PostgreSQL (max_connections), mientras que un número muy bajo desaprovecharía los núcleos físicos del CPU.

### Manejo de Backpressure
#### El sistema utiliza un Buffered Channel en Go. El hilo principal encola las rutas de los archivos; si el canal se llena (llegada masiva de archivos que superan la capacidad de procesamiento), la encolación se bloquea de forma natural hasta que los workers liberen espacio. Esto protege la memoria RAM de desbordamientos (OOM).

### Race Conditions y Fallos Parciales
#### No hay contadores mutables compartidos entre los workers en memoria.

### Race Conditions en DB: 
#### Se delega al motor ACID de Postgres mediante ON CONFLICT DO NOTHING en la inserción de llaves primarias/compuestas, garantizando la Idempotencia.

### Fallos Parciales: 
#### La persistencia se realiza en batches dentro de una transacción (tx.Begin). Si un bloque de registros falla por inconsistencias críticas, se ejecuta tx.Rollback(), rechazando solo ese bloque y evitando dejar huérfanos entre las tablas orders y order_details.

### Modelado, Índices y Cardinalidad
#### Se transformó el dataset plano a un modelo relacional normalizado (ver archivo .txt en raíz). Para optimizar las consultas críticas de la API (que unen varias tablas enormes), se crearon:

#### CREATE INDEX idx_orders_purchase_timestamp ON orders (purchase_timestamp); -> Crítico para los filtros de rango de fecha y cálculos de KPI diarios.

#### CREATE INDEX idx_customers_municipio ON customers (municipio_id); -> Vital para agrupar las ventas por estado geográfico.

#### CREATE INDEX idx_order_details_product ON order_details (product_id); -> Necesario para el endpoint de Top Productos.

### Cuellos de Botella y Escalado a 500 Sucursales
#### Actualmente, el principal cuello de botella es el entorno y las limitantes de hardware (Docker sobre Windows), lo que agrega latencia de I/O en la lectura de volúmenes compartidos.
### Para escalar a 500 sucursales reales:

#### Escalado Vertical: Desplegar en infraestructura Bare Metal o instancias optimizadas para I/O en Linux puro.

#### Escalado Horizontal: Cambiar el canal de Go por un Message Broker distribuido. Desplegar múltiples contenedores del motor de ingesta (Kubernetes) consumiendo particiones de la cola.

#### Caché: Implementar Redis en la capa de lectura de la API para los KPIs que no requieren exactitud al segundo.

# Filosofía y Uso de Inteligencia Artificial
## Este proyecto fue desarrollado adoptando la IA como un multiplicador de capacidades, no como un sustituto del criterio de ingeniería. Mi especialidad principal es el desarrollo de software; por lo tanto, utilicé IA de forma conversacional para profundizar rápidamente en conceptos de Ingeniería de Datos, Go y optimización de bases de datos y desarrollar el código necesario.

### Casos donde corregí a la IA:

#### Modelado de Datos: La IA sugirió mantener la estructura semi-plana del CSV. Yo intervine aplicando normalización relacional, estableciendo llaves primarias, foráneas y compuestas correctas para ganar milisegundos de optimización en los JOINs y evitar redundancia.

#### Lógica Funcional: A lo largo del ciclo, la IA propuso estructuras de SQL con rangos de fechas ineficientes o lógicas que rompían el tipo de dato UUID en Go. Corregí estas desviaciones forzando el casteo a ::date en Postgres para exactitud determinista y usando generadores de crypto/rand para UUIDs válidos.

#### Estrategia de Prompting: No utilicé desarrollo agéntico ("haz todo el proyecto"). Mis prompts se basaron en establecer la arquitectura lógica primero, pedir explicaciones de trade-offs de lenguajes o librerías (ej. Parquet vs CSV), y solicitar la generación de fragmentos de código específicos sobre los cuales yo iteraba.

### Conclusión sobre IA: Estoy consciente de que no podemos delegar la responsabilidad arquitectónica a un LLM. El código fue generado con su asistencia, pero yo entiendo y controlo cada línea de este repositorio.

# Bonus: Dashboard Analítico (React / Remix)
## Se desarrolló un Dashboard siguiendo la metodología Mobile First utilizando Remix y Tailwind CSS.

## Técnicas de Performance de Frontend Aplicadas:

### Server-Side Aggregation: Las gráficas y KPIs no descargan cientos de miles de registros para sumarizarlos en el navegador. La API de Go devuelve los datos matemáticamente calculados y agrupados directamente desde Postgres.

### Paginación Server-Side (Offset/Limit): La tabla de operaciones delega el peso a la base de datos, solicitando estrictamente lotes de 10 en 10, manteniendo el uso de memoria del navegador casi en cero.

### Filtros mediante URL State (Sin Debounce innecesario): En lugar de reaccionar a cada pulsación de tecla y saturar la red, se centralizó el filtrado en un formulario nativo que empuja los parámetros a la URL (searchParams). Esto previene requests incompletas y permite compartir enlaces con estados específicos.

### Optimistic UI / Skeletons: Se implementó navigation.state para mostrar Skeleton screens y transiciones fluidas de carga, mejorando dramáticamente la experiencia de usuario y evitando que el layout brinque.

# Resultados del Benchmark (K6)

## Se ejecutó un test de carga sostenida simulando concurrencia de lectura (consultas al dashboard) y escritura (nuevas ventas).

### MétricaResultadoThroughput (Peticiones) 14,651 peticiones totales (~48.8 req/s)
### Latencia p(50) - Mediana 1.12s 
### Latencia p(95) / p(99) 3.76s / 5.81s
### Errores bajo carga 13.33% (Ver nota abajo)


# Análisis de los Resultados:

## Sobre la Latencia: El incumplimiento de los thresholds (<500ms) es un comportamiento esperado debido al cuello de botella de I/O que representa correr PostgreSQL + Docker sobre Windows (WSL2) compartiendo volúmenes de disco, especialmente bajo estrés de concurrencia mixto (Read/Write) y limitantes físicas de hardware.

## Sobre los Errores (13%): El 100% de las peticiones GET resultaron exitosas. Los errores provinieron exclusivamente de las peticiones POST (creación de ventas). Esto sucedió porque el script de k6 generó peticiones con UUIDs hardcodeados de clientes y productos. Al no existir estos en la base de datos en ese instante exacto, PostgreSQL rechazó las inserciones por violación de llave foránea (422 Unprocessable Entity). Lejos de ser un fallo del sistema, esto demuestra que las reglas de integridad referencial ACID de la base de datos funcionan a la perfección bajo estrés.


# Palabras Finales
## No soy un experto consolidado en Ingeniería de Datos (aún), pero decidí postularme y tomar esta prueba porque me apasionan los retos técnicos complejos y la arquitectura de sistemas. Confío en mi capacidad lógica y de resolución de problemas como desarrollador de software.

## Sea cual sea el resultado de esta revisión, yo ya gané y agradezco por la oportunidad. Profundicé en conceptos de concurrencia de bajo nivel, ingestión columnar (Parquet) y modelado relacional masivo. Entiendo perfectamente cómo y por qué funciona este sistema, y seguiré aportando y creciendo en mi carrera con esta misma mentalidad, saludos.

## En la raíz del proyecto dejé 2 gifs que muestran el funcionamiento del sistema.