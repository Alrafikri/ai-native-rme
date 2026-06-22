# Product Requirements Document (PRD)

## AI-Native Clinic Management System (RME)

**Version:** 1.0  
**Status:** Draft  
**Target Market:** Indonesia — Klinik Kecil & Praktik Mandiri

---

## 1. Executive Summary

Aplikasi manajemen klinik berbasis web dengan Rekam Medis Elektronik (RME) yang **AI-native**, dirancang khusus untuk klinik kecil dan praktik mandiri di Indonesia. Sistem ini memenuhi kewajiban **Permenkes No. 24 Tahun 2022** tentang Rekam Medis Elektronik dan terintegrasi dengan platform nasional **SATUSEHAT** (HL7 FHIR R4).

Dibangun sebagai **Open Source** (source code publik, monetisasi via managed hosting).

---

## 2. Problem Statement

- **Manajemen manual**: Banyak klinik kecil di Indonesia masih menggunakan catatan kertas — rentan rusak, hilang, sulit dicari
- **Regulasi mewajibkan RME**: Permenkes 24/2022 mewajibkan seluruh fasyankes menyelenggarakan RME sejak 31 Desember 2023, dengan sanksi administratif bagi yang tidak patuh
- **Solusi existing mahal**: LinkHMS ($15-50/user/bulan), eClinic, dll — memberatkan klinik kecil dengan margin tipis
- **Belum ada yang AI-native**: Sistem RME di Indonesia masih bersifat "digitalisasi kertas", bukan memanfaatkan AI untuk meringankan beban dokumentasi dokter
- **Dokumentasi makan waktu**: Dokter menghabiskan 1-2 jam/hari untuk menulis rekam medis — waktu yang bisa dipakai untuk pasien

---

## 3. Target Users

### Primary: Dokter & Tenaga Medis
- Dokter umum, dokter gigi, bidan, perawat
- Klinik pratama, praktik mandiri
- 1-10 tenaga medis per lokasi

### Secondary: Staf Administrasi Klinik
- Admin pendaftaran, kasir, manajer klinik
- Butuh sistem yang cepat dipelajari, minim training

### Tertiary: Pasien
- Akses jadwal, riwayat, dan resep via portal/broadcast

---

## 4. Regulatory Compliance

| Regulasi | Kebutuhan |
|---|---|
| **Permenkes 24/2022** | RME wajib, rekam medis minimum 25 tahun, keamanan data, autentikasi digital |
| **KMK No. 1423/2022** | Standar variabel & metadata RME |
| **UU PDP No. 27/2022** | Enkripsi, consent, data portability |
| **SATUSEHAT** | Integrasi HL7 FHIR R4 — Patient, Encounter, Observation, Condition, Organization, Practitioner |
| **BPJS Kesehatan** | Integrasi P-Care untuk klaim |
| **UU ITE** | Tanda tangan elektronik, legalitas dokumen digital |

---

## 5. Feature Requirements

### 5.1 MVP Features (Phase 1)

#### P1 — Manajemen Pasien
- Registrasi pasien dengan NIK, nama, alamat, no telepon, BPJS (jika ada)
- Pencarian pasien cepat (nama, NIK, no RM)
- Riwayat kunjungan lengkap
- Status pasien: aktif / tidak aktif / dirujuk

#### P2 — Appointment & Antrian
- Jadwal dokter (harian/mingguan)
- Booking appointment (manual oleh admin atau broadcast link)
- Status antrian: menunggu -> diperiksa -> selesai
- Check-in pasien

#### P3 — Rekam Medis Elektronik (RME)
- **Structured SOAP** (Subjective, Objective, Assessment, Plan)
- Input: anamnesis, pemeriksaan fisik, diagnosis (ICD-10), tindakan (ICD-9-CM), resep, lab
- Template per keluhan umum (ISPA, hipertensi, DM, dll)
- Vitals sign charting (tekanan darah, nadi, suhu, respiratory rate, SpO2)
- Cetak resume medis (Pasien bisa bawa rujukan)
- Digital signature untuk autentikasi

#### P4 — Billing & Pembayaran
- Tarif layanan per tindakan
- Invoice otomatis dari tindakan/resep
- Pembayaran tunai & non-tunai
- Laporan keuangan harian/bulanan

#### P5 — Farmasi & Inventory
- Stok obat masuk/keluar
- Resep otomatis kurangi stok
- Peringatan obat akan expired
- Riwayat transaksi farmasi

#### P6 — Lab & Pemeriksaan
- Order lab (darah, urine, dll)
- Entry hasil lab
- Template hasil lab umum

#### P7 — Laporan & Dashboard
- Dashboard real-time: jumlah pasien hari ini, revenue, antrian
- Laporan: kunjungan, diagnosis, revenue, resep
- Ekspor data (CSV/Excel)

### 5.2 AI Features

#### A1 — Ambient Clinical Documentation (Priority: HIGH)
- Rekaman suara konsultasi dokter-pasien via browser
- **ASR** (Automatic Speech Recognition) via cloud API (Whisper/GCP STT) — mendukung Bahasa Indonesia
- **LLM** (GPT-4o / Gemini) generate structured SOAP notes dari transkrip
- Dokter review & edit sebelum simpan ke RME
- **Target**: Hemat 50-70% waktu dokumentasi

#### A2 — Clinical Decision Support (CDSS) (Priority: HIGH)
- **Drug Interaction Checker**: Cek interaksi obat saat input resep — LLM + database obat (ISO/BPOM)
- **Diagnosis Suggestion**: Berdasarkan gejala & pemeriksaan fisik, LLM generate differential diagnosis
- **Clinical Guidelines**: RAG-based — ambil dari referensi PDPI, IDI, PERKI, dll
- **Referral Recommendation**: Rekomendasi rujukan spesialis berdasarkan diagnosis

#### A3 — AI Features (Phase 2)
- Predictive no-show (prediksi pasien tidak datang)
- Auto-reminder via WA/SMS
- Smart scheduling
- Inventory forecasting

### 5.3 SATUSEHAT Integration (Wajib)

| FHIR Resource | Mapping |
|---|---|
| `Patient` | Data pasien (NIK, nama, alamat, dll) |
| `Practitioner` | Data dokter/tenaga medis |
| `Organization` | Data klinik |
| `Location` | Poli/ruangan |
| `Encounter` | Kunjungan pasien |
| `Observation` | Vitals, hasil lab |
| `Condition` | Diagnosis (ICD-10) |
| `MedicationRequest` | Resep obat |
| `Composition` | Resume medis |

Authentikasi: OAuth2 Client Credentials (sesuai spesifikasi SATUSEHAT).

---

## 6. Arsitektur Teknis

### 6.1 Overview

```
Browser ──► CDN ──► Next.js (Edge/Server) ──► Go API Gateway ──► Go Services
                                      │                           │
                                      │                    ┌──────┴──────┐
                                      │                    │  AI Service │
                                      │                    │ (Cloud API) │
                                      │                    └──────┬──────┘
                                      │                           │
                                      └───────────────────────────┤
                                                                  │
                                                     ┌────────────┴────────────┐
                                                     │  PostgreSQL  │  Redis   │
                                                     │  S3/MinIO    │  RabbitMQ│
                                                     └─────────────────────────┘
```

### 6.2 Tech Stack Final

| Layer | Technology |
|---|---|
| **Frontend** | Next.js 14+ (App Router), TypeScript |
| **UI** | shadcn/ui + Tailwind CSS |
| **State** | TanStack Query + Zustand |
| **Backend** | Go (Gin/Echo), pgx, sqlc |
| **Database** | PostgreSQL 16 |
| **Cache/Queue** | Redis + RabbitMQ |
| **Storage** | S3/MinIO |
| **AI-ASR** | Cloud API (Whisper/GCP STT) — Bahasa Indonesia |
| **AI-LLM** | Cloud API (GPT-4o / Gemini 2.5) |
| **AI-CDSS** | Cloud LLM + local RAG vector DB |
| **Search** | Meilisearch / pg_search |
| **Monitoring** | Prometheus + Grafana + Sentry |
| **Deployment** | Docker + Kubernetes (GCP/AWS/IDC) |

### 6.3 Data Model (Core Entities)

**Tenant** -> { Clinic, Staff[], Services[] }

**Clinic** -> { name, address, phone, bpjs_registration, satusehat_org_id }

**Staff** -> { role (admin/doctor/nurse/pharmacist), name, SIP, STR }

**Patient** -> { nik, name, birth_date, address, phone, bpjs_id, medical_record_no }

**Appointment** -> { patient, doctor, datetime, status, complaint }

**Encounter** -> { patient, doctor, datetime, type (new/follow-up), status }

**MedicalRecord (SOAP)** -> { encounter_id, subjective, objective, assessment, plan, icd10_codes, icd9cm_codes }

**Prescription** -> { encounter_id, drug, dosage, qty, note, status }

**LabOrder** -> { encounter_id, test_type, result, status }

**Invoice** -> { encounter_id, items[], total, payment_method, status }

---

## 7. UX Principles

1. **Sederhana & Cepat** — minim klik, pencarian cepat, mobile-responsive
2. **Bahasa Indonesia** — seluruh UI dalam Bahasa Indonesia, istilah medis standar
3. **Offline-resilient** — tetap bisa input data walau koneksi terputus (sync saat online)
4. **Dark mode** — ramah untuk dokter yang sering praktek malam
5. **Shortcut keyboard** — power user friendly untuk admin yang sibuk

---

## 8. Milestones

| Phase | Scope | Timeline |
|---|---|---|
| **P1: Foundation** | Auth, multi-tenant, pasien, appointment, basic EMR, billing, FHIR foundation | 8-10 minggu |
| **P2: Clinical Core** | Complete EMR, farmasi, lab, BPJS, SATUSEHAT sync, reporting | 6-8 minggu |
| **P3: AI Integration** | Ambient documentation (ASR + LLM), CDSS (drug checker, diagnosis suggestion) | 8-10 minggu |
| **P4: Scale** | Advanced analytics, predictive, WA integration, mobile app | Ongoing |

---

## 9. Key Metrics

| Metric | Target |
|---|---|
| Waktu dokumentasi per pasien | < 2 menit (manual) -> < 30 detik (AI-assisted) |
| Pasien per dokter per hari | 20-30 (manual) -> 30-50 (AI-assisted) |
| Time-to-value (setup klinik baru) | < 1 jam |
| Uptime SLA | 99.9% |
| Response time API (p95) | < 200ms |

---

## 10. Monetization (Open Source Model)

| Tier | Price | Features |
|---|---|---|
| **Community (OSS)** | Gratis | Self-hosted, all features, community support |
| **Cloud (Managed)** | Rp 100-300k/bulan | Hosted, backup, priority support, SLA |
| **Enterprise** | Custom | On-premise, dedicated support, custom integration |
