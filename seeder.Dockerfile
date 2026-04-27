FROM python:3.11-slim
WORKDIR /app
RUN pip install pandas psycopg2-binary unidecode
COPY . .
CMD ["python", "dataset/seeding.py"]