# Load Test Report

Целевой эндпоинт:
- `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`

target: http://localhost:8080/rooms/5d8a648d-7b3e-4097-aaef-81a37def1de0/slots/list?date=2026-03-25
requests: 200
concurrency: 20
successes: 200
failures: 0
avg: 85.448961ms
p50: 75.0006ms
p95: 145.0769ms
p99: 168.8777ms

avg - среднее время ответа (~85 ms)

p50 - медиана: 50% запросов выполняются быстрее ~75 ms

p95 - 95% запросов выполняются быстрее ~145 ms

p99 - 99% запросов выполняются быстрее ~169 ms (есть небольшой хвост задержек)



