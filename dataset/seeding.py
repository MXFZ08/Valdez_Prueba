import pandas as pd
import psycopg2
from psycopg2 import extras
from unidecode import unidecode
import sys
import os

# Configuración para Docker
conn_params = {
    "host": "db",  # <--- IMPORTANTE: 'db' es el nombre del servicio en docker-compose
    "port": "5432",
    "database": "ValdezPrueba",
    "user": "user_valdez",
    "password": "password_valdez"
}

def clean(text):
    if pd.isna(text): return None
    return unidecode(str(text).lower().strip())

def seed_catalogs():
    conn = None
    try:
        conn = psycopg2.connect(**conn_params)
        conn.set_client_encoding('UTF8')
        cur = conn.cursor()
        print("--- CONEXION EXITOSA ---")

        # 1. CREACIÓN DE ESTRUCTURA (DDL)
        print("Creando estructura de tablas...")
        ddl = """
        CREATE TABLE IF NOT EXISTS estados (
            id SERIAL PRIMARY KEY,
            sigla CHAR(2) UNIQUE NOT NULL,
            nombre_estado VARCHAR(50) NOT NULL
        );

        CREATE TABLE IF NOT EXISTS municipios (
            id SERIAL PRIMARY KEY,
            nombre_municipio VARCHAR(255) NOT NULL,
            estado_id INT REFERENCES estados(id)
        );

        CREATE TABLE IF NOT EXISTS categorias (
            id SERIAL PRIMARY KEY,
            nombre_categoria_pt VARCHAR(255) UNIQUE,
            nombre_categoria_en VARCHAR(255)
        );

        CREATE TABLE IF NOT EXISTS order_status (
            id SERIAL PRIMARY KEY,
            descripcion VARCHAR(50) UNIQUE NOT NULL
        );

        CREATE TABLE IF NOT EXISTS payment_methods (
            id SERIAL PRIMARY KEY,
            descripcion VARCHAR(50) UNIQUE NOT NULL
        );

        CREATE TABLE IF NOT EXISTS geolocalizacion (
            zip_code_prefix INT PRIMARY KEY,
            latitud DECIMAL(10, 8),
            longitud DECIMAL(11, 8),
            municipio_id INT REFERENCES municipios(id)
        );

        CREATE TABLE IF NOT EXISTS customers (
            customer_id UUID PRIMARY KEY,
            customer_unique_id UUID NOT NULL,
            zip_code_prefix INT REFERENCES geolocalizacion(zip_code_prefix),
            municipio_id INT REFERENCES municipios(id)
        );

        CREATE TABLE IF NOT EXISTS sellers (
            seller_id UUID PRIMARY KEY,
            zip_code_prefix INT REFERENCES geolocalizacion(zip_code_prefix),
            municipio_id INT REFERENCES municipios(id)
        );

        CREATE TABLE IF NOT EXISTS products (
            product_id UUID PRIMARY KEY,
            categoria_id INT REFERENCES categorias(id),
            product_name_length INT,
            product_description_length INT,
            product_photos_qty INT,
            product_weight_g INT,
            product_length_cm INT,
            product_height_cm INT,
            product_width_cm INT
        );

        CREATE TABLE IF NOT EXISTS orders (
            order_id UUID PRIMARY KEY,
            customer_id UUID REFERENCES customers(customer_id),
            status_id INT REFERENCES order_status(id),
            purchase_timestamp TIMESTAMP NOT NULL,
            approved_at TIMESTAMP,
            delivered_carrier_date TIMESTAMP,
            delivered_customer_date TIMESTAMP,
            estimated_delivery_date TIMESTAMP
        );

        CREATE TABLE IF NOT EXISTS order_details (
            order_id UUID REFERENCES orders(order_id),
            order_item_id INT,
            product_id UUID REFERENCES products(product_id),
            seller_id UUID REFERENCES sellers(seller_id),
            shipping_limit_date TIMESTAMP,
            price DECIMAL(12, 4) NOT NULL,
            freight_value DECIMAL(12, 4) NOT NULL,
            PRIMARY KEY (order_id, order_item_id)
        );

        CREATE TABLE IF NOT EXISTS order_payments_details (
            order_id UUID REFERENCES orders(order_id),
            payment_sequential INT,
            payment_type_id INT REFERENCES payment_methods(id),
            payment_installments INT,
            payment_value DECIMAL(12, 4) NOT NULL,
            PRIMARY KEY (order_id, payment_sequential)
        );

        CREATE INDEX IF NOT EXISTS idx_orders_purchase_timestamp ON orders (purchase_timestamp);
        CREATE INDEX IF NOT EXISTS idx_customers_municipio ON customers (municipio_id);
        CREATE INDEX IF NOT EXISTS idx_order_details_product ON order_details (product_id);
        """
        cur.execute(ddl)
        conn.commit()

        # 2. SEEDING DE DATOS (Tu lógica actual de Python)
        print("Poblando catálogos y dimensiones...")
        
        # Estados
        mapa_est = {'AC': 'Acre', 'AL': 'Alagoas', 'AM': 'Amazonas', 'AP': 'Amapa', 'BA': 'Bahia', 'CE': 'Ceara', 'DF': 'Distrito Federal', 'ES': 'Espirito Santo', 'GO': 'Goias', 'MA': 'Maranhao', 'MG': 'Minas Gerais', 'MS': 'Mato Grosso do Sul', 'MT': 'Mato Grosso', 'PA': 'Para', 'PB': 'Paraiba', 'PE': 'Pernambuco', 'PI': 'Piaui', 'PR': 'Parana', 'RJ': 'Rio de Janeiro', 'RN': 'Rio Grande do Norte', 'RO': 'Rondonia', 'RR': 'Roraima', 'RS': 'Rio Grande do Sul', 'SC': 'Santa Catarina', 'SE': 'Sergipe', 'SP': 'Sao Paulo', 'TO': 'Tocantins'}
        extras.execute_batch(cur, "INSERT INTO estados (sigla, nombre_estado) VALUES (%s, %s) ON CONFLICT DO NOTHING", [(s, n) for s, n in mapa_est.items()])
        
        # Order Status
        statuses = [('delivered',), ('shipped',), ('processing',), ('canceled',), ('invoiced',), ('unavailable',), ('created',), ('approved',)]
        extras.execute_batch(cur, "INSERT INTO order_status (descripcion) VALUES (%s) ON CONFLICT DO NOTHING", statuses)
        
        # Payment Methods
        methods = [('credit_card',), ('boleto',), ('voucher',), ('debit_card',), ('not_defined',)]
        extras.execute_batch(cur, "INSERT INTO payment_methods (descripcion) VALUES (%s) ON CONFLICT DO NOTHING", methods)

        # 3. MUNICIPIOS
        print("Procesando municipios...")
        df_cust = pd.read_csv('dataset/olist_customers_dataset.csv', encoding='ISO-8859-1')
        df_sell = pd.read_csv('dataset/olist_sellers_dataset.csv', encoding='ISO-8859-1')
        df_geo_raw = pd.read_csv('dataset/olist_geolocation_dataset.csv', encoding='ISO-8859-1')
        
        todos_m = pd.concat([
            df_cust[['customer_city', 'customer_state']].rename(columns={'customer_city':'c', 'customer_state':'s'}),
            df_sell[['seller_city', 'seller_state']].rename(columns={'seller_city':'c', 'seller_state':'s'}),
            df_geo_raw[['geolocation_city', 'geolocation_state']].rename(columns={'geolocation_city':'c', 'geolocation_state':'s'})
        ]).drop_duplicates()
        
        cur.execute("SELECT id, sigla FROM estados")
        map_est_db = {sigla: id_est for id_est, sigla in cur.fetchall()}
        data_m = [(clean(r['c']), map_est_db.get(r['s'])) for _, r in todos_m.iterrows() if r['s'] in map_est_db]
        extras.execute_batch(cur, "INSERT INTO municipios (nombre_municipio, estado_id) VALUES (%s, %s) ON CONFLICT DO NOTHING", data_m)

        # 4. GEOLOCALIZACION (Triangulacion e Imputacion)
        print("Calculando centroides geograficos...")
        cur.execute("SELECT id, nombre_municipio FROM municipios")
        map_mun = {nom: id_m for id_m, nom in cur.fetchall()}

        geo_agg = df_geo_raw.groupby('geolocation_zip_code_prefix').agg({
            'geolocation_lat': 'mean',
            'geolocation_lng': 'mean',
            'geolocation_city': 'first'
        }).reset_index()

        zips_necesarios = pd.concat([
            df_cust[['customer_zip_code_prefix', 'customer_city']].rename(columns={'customer_zip_code_prefix':'zip', 'customer_city':'city'}),
            df_sell[['seller_zip_code_prefix', 'seller_city']].rename(columns={'seller_zip_code_prefix':'zip', 'seller_city':'city'})
        ]).drop_duplicates(subset=['zip'])

        zips_existentes = set(geo_agg['geolocation_zip_code_prefix'])
        zips_faltantes = zips_necesarios[~zips_necesarios['zip'].isin(zips_existentes)]

        mun_coords = geo_agg.copy()
        mun_coords['city_clean'] = mun_coords['geolocation_city'].apply(clean)
        mun_means = mun_coords.groupby('city_clean').agg({'geolocation_lat':'mean', 'geolocation_lng':'mean'}).to_dict('index')

        data_geo = []
        for _, r in geo_agg.iterrows():
            data_geo.append((int(r['geolocation_zip_code_prefix']), r['geolocation_lat'], r['geolocation_lng'], map_mun.get(clean(r['geolocation_city']))))

        for _, r in zips_faltantes.iterrows():
            c_clean = clean(r['city'])
            coords = mun_means.get(c_clean, {'geolocation_lat': 0.0, 'geolocation_lng': 0.0})
            data_geo.append((int(r['zip']), coords['geolocation_lat'], coords['geolocation_lng'], map_mun.get(c_clean)))

        extras.execute_batch(cur, "INSERT INTO geolocalizacion (zip_code_prefix, latitud, longitud, municipio_id) VALUES (%s, %s, %s, %s) ON CONFLICT DO NOTHING", data_geo)

        # 5. PRODUCTOS Y CATEGORIAS
        print("Cargando productos...")
        df_cat = pd.read_csv('dataset/product_category_name_translation.csv', encoding='ISO-8859-1')
        extras.execute_batch(cur, "INSERT INTO categorias (nombre_categoria_pt, nombre_categoria_en) VALUES (%s, %s) ON CONFLICT DO NOTHING", df_cat.values.tolist())
        
        cur.execute("SELECT id, nombre_categoria_pt FROM categorias")
        map_cat = {nom: cid for cid, nom in cur.fetchall()}
        
        df_prod = pd.read_csv('dataset/olist_products_dataset.csv', encoding='ISO-8859-1')
        data_p = []
        for _, r in df_prod.iterrows():
            data_p.append((
                r['product_id'], map_cat.get(r['product_category_name']), 
                r['product_name_lenght'] if pd.notna(r['product_name_lenght']) else 0,
                r['product_description_lenght'] if pd.notna(r['product_description_lenght']) else 0,
                r['product_photos_qty'] if pd.notna(r['product_photos_qty']) else 0,
                r['product_weight_g'] if pd.notna(r['product_weight_g']) else 0,
                r['product_length_cm'] if pd.notna(r['product_length_cm']) else 0,
                r['product_height_cm'] if pd.notna(r['product_height_cm']) else 0,
                r['product_width_cm'] if pd.notna(r['product_width_cm']) else 0
            ))
        extras.execute_batch(cur, "INSERT INTO products VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s) ON CONFLICT DO NOTHING", data_p)

        # 6. ACTORES (Customers y Sellers)
        print("Cargando clientes y vendedores...")
        data_c = [(r['customer_id'], r['customer_unique_id'], int(r['customer_zip_code_prefix']), map_mun.get(clean(r['customer_city']))) for _, r in df_cust.iterrows()]
        extras.execute_batch(cur, "INSERT INTO customers (customer_id, customer_unique_id, zip_code_prefix, municipio_id) VALUES (%s, %s, %s, %s) ON CONFLICT DO NOTHING", data_c)

        data_s = [(r['seller_id'], int(r['seller_zip_code_prefix']), map_mun.get(clean(r['seller_city']))) for _, r in df_sell.iterrows()]
        extras.execute_batch(cur, "INSERT INTO sellers (seller_id, zip_code_prefix, municipio_id) VALUES (%s, %s, %s) ON CONFLICT DO NOTHING", data_s)

        conn.commit()
        print("--- EXITO: BASE DE DATOS LISTA ---")

    except Exception as e:
        print(f"ERROR en linea {sys.exc_info()[-1].tb_lineno}: {e}")
        if conn: conn.rollback()

if __name__ == "__main__":
    seed_catalogs()