import pandas as pd
import numpy as np
from unidecode import unidecode
import os

# Carpeta de salida para el benchmark de Go
output_dir = 'data_parquet'
os.makedirs(output_dir, exist_ok=True)

def clean_str(text):
    if pd.isna(text): return None
    return unidecode(str(text).lower().strip())

def prepare_data_parquet():    
    print("Iniciando preparación de datos para benchmark...")
    
    # 1. Cargar datasets (Usamos ISO-8859-1 para evitar errores de bytes brasileños)
    try:
        orders = pd.read_csv('../dataset/olist_orders_dataset.csv', encoding='ISO-8859-1')
        items = pd.read_csv('../dataset/olist_order_items_dataset.csv', encoding='ISO-8859-1')
        print("Datasets cargados correctamente.")
    except FileNotFoundError:
        print("Error: No se encontraron los archivos CSV en la carpeta /dataset")
        return

    # 2. Normalizar Fechas
    print("Normalizando tipos de datos...")
    date_cols = ['order_purchase_timestamp', 'order_approved_at', 
                 'order_delivered_carrier_date', 'order_delivered_customer_date', 
                 'order_estimated_delivery_date']
    
    for col in date_cols:
        orders[col] = pd.to_datetime(orders[col])
    
    # 3. Unir tablas (Orders + Items)
    # Importante: Esto crea duplicados de order_id si hay varios ítems, por eso el paso 5 es vital.
    full_data = orders.merge(items, on='order_id')
    
    # 4. Limpieza de strings necesaria para el mapeo de Go
    # Limpiamos el status para que coincida con nuestro statusMap en Go
    full_data['order_status'] = full_data['order_status'].apply(clean_str)

    # 5. PARTICIONAMIENTO INTELIGENTE (Evita Deadlocks)
    print("Aplicando particionamiento por afinidad de Order_ID...")
    
    # Obtenemos los IDs de órdenes únicos y los mezclamos
    unique_order_ids = full_data['order_id'].unique()
    np.random.seed(42) # Para que el benchmark sea reproducible
    np.random.shuffle(unique_order_ids)
    
    # Dividimos los IDs únicos en 50 grupos
    order_chunks = np.array_split(unique_order_ids, 50)
    
    print(f"Generando 50 archivos Parquet en /{output_dir}...")
    
    for i, id_chunk in enumerate(order_chunks):
        # Filtramos el dataframe original: todas las filas que pertenezcan a este grupo de IDs
        # Esto asegura que una orden NUNCA esté repartida en dos archivos diferentes.
        df_branch = full_data[full_data['order_id'].isin(id_chunk)]
        
        file_path = os.path.join(output_dir, f'branch_{i + 1}.parquet')
        
        # Guardamos en Parquet usando pyarrow
        # index=False reduce el tamaño del archivo y mejora la lectura en Go
        df_branch.to_parquet(file_path, index=False, engine='pyarrow')
        
        if (i + 1) % 10 == 0:
            print(f"   [Verificación] Archivo {i + 1}/50 creado con {len(df_branch)} registros.")

    print(f"PROCESO COMPLETADO.")
    print(f"Total de registros procesados: {len(full_data)}")

if __name__ == "__main__":
    prepare_data_parquet()