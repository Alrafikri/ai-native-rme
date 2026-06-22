# KlinikAI — AI-Native RME

Rekam Medis Elektronik berbasis AI untuk klinik kecil dan praktik mandiri di Indonesia. Open source (AGPL).

## Fitur

- **Manajemen Pasien** — CRUD, pencarian, riwayat
- **Janji Temu** — penjadwalan, antrian, check-in
- **Rekam Medis (SOAP)** — pencatatan konsultasi dengan format Subjective, Objective, Assessment, Plan
- **Penagihan** — invoice otomatis, pembayaran tunai/QRIS/transfer
- **Farmasi & Inventaris** — stok obat/BMHP/alkes, status kadaluarsa
- **Multi-tenant** — satu instance untuk banyak klinik
- **SATUSEHAT** — interoperabilitas FHIR R4 (HL7)

## Tech Stack

| Layer | Teknologi |
|-------|-----------|
| **Frontend** | Next.js 14 (App Router), TypeScript, Tailwind CSS, shadcn/ui |
| **Backend** | Go (Gin), pgx + sqlc |
| **Database** | PostgreSQL 16, Redis 7 |
| **AI** | Cloud LLM (GPT-4o/Gemini), Cloud ASR (Whisper) |
| **Infra** | Docker, Kubernetes |

## Prasyarat

- Go 1.25+
- Node.js 22+
- pnpm 9+
- Docker Desktop (PostgreSQL + Redis)
- sqlc (opsional, untuk regenerate query)

## Menjalankan Lokal

```bash
# 1. Start database
docker compose -f infra/docker/docker-compose.yml up -d

# 2. Start backend (terminal 1)
cd backend && go run ./cmd/api

# 3. Start frontend (terminal 2)
pnpm dev
```

Buka `http://localhost:3000` — login demo:

| Email | Password | Role |
|-------|----------|------|
| admin@demo.com | password | Admin |
| dr.sari@demo.com | password | Dokter |

## Struktur Proyek

```
ai_native_rme/
├── apps/web/           — Next.js frontend
├── backend/
│   ├── cmd/api/        — Entry point
│   ├── internal/
│   │   ├── domain/     — Constants & types
│   │   ├── handler/    — HTTP handlers
│   │   ├── middleware/  — Auth & tenant
│   │   ├── repository/ — Database layer (sqlc)
│   │   └── service/    — Business logic
│   └── migrations/     — PostgreSQL migrations
├── infra/
│   └── docker/         — Docker Compose
└── docs/               — Dokumentasi
```

## API Endpoints

| Method | Path | Deskripsi |
|--------|------|-----------|
| POST | `/api/v1/auth/login` | Login |
| GET | `/api/v1/auth/me` | Current user |
| GET/POST | `/api/v1/patients` | List/search + create pasien |
| GET/POST | `/api/v1/appointments` | List by date + create janji |
| GET | `/api/v1/doctors` | List dokter |
| POST | `/api/v1/encounters` | Mulai konsultasi |
| POST | `/api/v1/encounters/:id/soap` | Simpan SOAP |
| POST | `/api/v1/encounters/:id/complete` | Selesai + generate invoice |
| GET/POST | `/api/v1/invoices` | List + pay tagihan |
| GET/POST | `/api/v1/inventory` | List + create item farmasi |

## Lisensi

AGPL-3.0 — lihat [LICENSE](LICENSE).
