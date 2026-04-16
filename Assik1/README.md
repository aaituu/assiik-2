# Medical Scheduling Platform – Assignment 1

A two-service REST API built in Go using **Clean Architecture** and **Gin**.

---

## Architecture

Both services follow a strict layered structure:

```
cmd/            → entry point (wires dependencies, starts server)
internal/
  model/        → plain data structs (no logic)
  repository/   → data access, hidden behind an interface (in-memory map)
  usecase/      → all business logic
  transport/http/ → HTTP handlers (parse request → call usecase → return response)
```

### Data Ownership

| Service               | Owns              | Port  |
|-----------------------|-------------------|-------|
| `doctor-service`      | Doctor records    | 8080  |
| `appointment-service` | Appointment records | 8081 |

Appointments reference doctors by `doctor_id`. The appointment service never copies doctor data — it calls the doctor service at request time to verify the doctor exists.

---

## Services

### doctor-service

Manages doctors. Each doctor has:
- `id` – auto-generated UUID
- `full_name`, `specialization`, `email` – required; email must be unique

**Endpoints**

| Method | Path            | Description      |
|--------|-----------------|------------------|
| POST   | `/doctors`      | Create a doctor  |
| GET    | `/doctors`      | List all doctors |
| GET    | `/doctors/:id`  | Get by ID        |

---

### appointment-service

Manages appointments. Each appointment has:
- `id` – auto-generated UUID
- `title`, `description`, `doctor_id` – title and doctor_id required
- `status` – one of `new`, `in_progress`, `done`

**Status transitions**: `new → in_progress → done`. Transitioning from `done` back to `new` is **forbidden**.

On creation the service calls `doctor-service` to verify the doctor exists. If the doctor service is unreachable, a `502` error is returned and the error is logged.

**Endpoints**

| Method | Path                          | Description           |
|--------|-------------------------------|-----------------------|
| POST   | `/appointments`               | Create an appointment |
| GET    | `/appointments`               | List all              |
| GET    | `/appointments/:id`           | Get by ID             |
| PATCH  | `/appointments/:id/status`    | Update status         |

---

## How to Run

You need **Go 1.21+** installed.

### 1. Start doctor-service

```powershell
cd doctor-service
go mod tidy
go run ./cmd/main.go
```

Runs on **http://localhost:8080**

### 2. Start appointment-service (new terminal)

```powershell
cd appointment-service
go mod tidy
go run ./cmd/main.go
```

Runs on **http://localhost:8081**

By default the appointment service looks for the doctor service at `http://localhost:8080`.  
Override with the `DOCTOR_SERVICE_URL` environment variable if needed.

---

## Quick Test (curl)

```bash
# Create a doctor
curl -s -X POST http://localhost:8080/doctors \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Alice Smith","specialization":"Cardiology","email":"alice@example.com"}'

# List doctors
curl -s http://localhost:8080/doctors

# Create an appointment (replace <doctor_id> with the id from above)
curl -s -X POST http://localhost:8081/appointments \
  -H "Content-Type: application/json" \
  -d '{"title":"Annual Checkup","description":"Routine exam","doctor_id":"<doctor_id>"}'

# Advance status to in_progress (replace <appointment_id>)
curl -s -X PATCH http://localhost:8081/appointments/<appointment_id>/status \
  -H "Content-Type: application/json" \
  -d '{"status":"in_progress"}'

# Advance to done
curl -s -X PATCH http://localhost:8081/appointments/<appointment_id>/status \
  -H "Content-Type: application/json" \
  -d '{"status":"done"}'

# Try forbidden transition (done → new) — expect 400 error
curl -s -X PATCH http://localhost:8081/appointments/<appointment_id>/status \
  -H "Content-Type: application/json" \
  -d '{"status":"new"}'
```
