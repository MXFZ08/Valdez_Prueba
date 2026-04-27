import http from 'k6/http';
import { check } from 'k6';

// Requisito 3.3 y 3.5: Carga sostenida
export const options = {
    stages: [
        { duration: '30s', target: 50 },  // Ramp-up a 50 usuarios
        { duration: '4m', target: 100 },  // Carga sostenida de 100 usuarios
        { duration: '30s', target: 0 },   // Ramp-down
    ],
    thresholds: {
        http_req_duration: ['p(95)<500', 'p(99)<1000'], // Latencia p95 menor a 500ms
        http_req_failed: ['rate<0.01'],                 // Menos del 1% de errores
    },
};

// --- EL CAMBIO ESTÁ AQUÍ ---
// Usamos "app" porque es el nombre del servicio en docker-compose.yml
const BASE_URL = 'http://app:8080'; 

// Usamos UUIDs reales del dataset para que el POST no falle por Foreign Keys
const PAYLOAD_POST = JSON.stringify({
    customer_id: "3ce4364772647614d9b62f790251783f",
    seller_id: "4869f7a5df12cd03004618ec57357c4a",
    product_id: "4244733e06e7ecb4970a6e2683c13e9a",
    price: 149.90,
    freight_value: 18.20
});

const HEADERS = { 'Content-Type': 'application/json' };

export default function () {
    // 1. Simular lectura del Dashboard Principal
    let resEstado = http.get(`${BASE_URL}/ventas/por-estado?inicio=2018-01-01`);
    check(resEstado, { 'GET Estados status 200': (r) => r.status === 200 });

    // 2. Simular lectura de Lista de Ventas
    let resVentas = http.get(`${BASE_URL}/ventas?limit=10&estado=SP`);
    check(resVentas, { 'GET Ventas status 200': (r) => r.status === 200 });

    // 3. Simular creación de nueva orden (Ratio Read/Write realista)
    if (Math.random() < 0.3) {
        let resPost = http.post(`${BASE_URL}/ventas`, PAYLOAD_POST, { headers: HEADERS });
        check(resPost, { 'POST Venta status 201': (r) => r.status === 201 });
    }
}