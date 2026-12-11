# Sumoslop — Project Brief

> A simplified recreation of Sumopod's cloud infrastructure and AI platform.

## 1. Overview

**Sumoslop** adalah proyek implementasi ulang platform cloud infrastructure dan AI marketplace yang terinspirasi dari [Sumopod](https://sumopod.com/).

Proyek ini dibuat sebagai technical assessment untuk program internship Sumopod, dengan tujuan menunjukkan kemampuan Fullstack Engineering melalui pembangunan aplikasi end-to-end yang memiliki fitur autentikasi, billing, payment integration, container deployment, dan AI services.

Sumoslop bukan sekadar UI clone. Setiap fitur diupayakan memiliki backend logic, database persistence, dan alur bisnis yang berfungsi.

## 2. Objectives

- Membangun aplikasi fullstack menggunakan teknologi yang relevan dengan ekosistem Sumopod.
- Memahami implementasi SaaS berbasis cloud infrastructure.
- Mengimplementasikan sistem billing dan payment yang aman.
- Mengintegrasikan layanan AI melalui API.
- Menerapkan praktik software engineering yang baik, termasuk security, testing, dan documentation.

## 3. Core Features

### P0 — Authentication & Dashboard

- User registration dan login.
- Session management dan logout.
- Dashboard overview.
- User profile management.

### P0 — Wallet & Billing

- Wallet balance.
- Transaction history.
- Top-up balance.
- Managed Payment Sandbox integration.
- Payment status tracking.
- Webhook verification.
- Idempotent payment processing.

### P1 — Container Deployment

- Container template catalog.
- Create container deployment.
- Start, stop, restart, dan delete container.
- Deployment status monitoring.
- Resource configuration.

### P1 — AI Marketplace

- AI model catalog.
- Model information dan pricing.
- AI API key management.
- AI playground.
- OpenAI-compatible API integration.
- Usage tracking dan billing.

### P2 — Additional Features

- Usage analytics.
- Audit logs.
- Admin dashboard.
- Resource monitoring.

## 4. Technology Stack

| Layer             | Technology                      |
| ----------------- | ------------------------------- |
| Frontend          | React + Vite                    |
| Backend           | Go (Golang)                     |
| Database          | PostgreSQL                      |
| Cache / Queue     | Redis                           |
| Container Runtime | Docker                          |
| API Communication | REST API / JSON                 |
| Payment           | Sumopod Managed Payment Sandbox |
| AI Integration    | Sumopod AI API                  |
| Frontend Hosting  | Cloudflare Pages                |
| Backend Hosting   | VPS / Cloud Infrastructure      |

## 5. Architecture

```text
                  USER
                   |
                   v
           React + Vite
                   |
                REST API
                   |
                   v
              Go Backend
                   |
        +----------+----------+
        |          |          |
        v          v          v
   PostgreSQL    Redis      Services
        |          |          |
        |          |     +----+-----+
        |          |     |    |     |
        v          v     v    v     v
     Storage    Cache  Docker Payment AI API
```

### Backend Modules

- Authentication
- User Management
- Wallet & Billing
- Payment Integration
- Container Management
- AI Marketplace
- API Key Management
- Usage Tracking

## 6. Security Considerations

- Secure authentication and session management.
- Password hashing where applicable.
- Resource ownership validation.
- Role-based authorization.
- Input validation.
- API rate limiting.
- Payment webhook signature verification.
- Idempotent transaction processing.
- Secure API key storage.
- Container isolation and resource limits.
- Audit logging for sensitive operations.

## 7. Development Approach

Development will follow a vertical-slice approach, prioritizing functional user journeys over isolated UI implementation.

1. Project foundation and authentication.
2. Dashboard and user management.
3. Wallet and payment integration.
4. Container deployment.
5. AI marketplace and API integration.
6. Testing, security review, and deployment.

Each feature should be independently testable and integrated into the overall application.

## 8. Expected Deliverables

- Functional web application.
- Frontend and backend source code.
- Database schema and migrations.
- REST API documentation.
- Docker Compose configuration.
- Environment variable example.
- Unit and integration tests.
- Architecture documentation.
- Deployment documentation.
- Demo video demonstrating core features.

## 9. Success Criteria

Sumoslop is considered ready for submission when:

- Users can register, authenticate, and access their dashboard.
- Users can perform top-up transactions through the payment sandbox.
- Payment webhooks are securely verified and processed.
- Users can deploy and manage containers.
- Users can interact with integrated AI services.
- Core data persists correctly in PostgreSQL.
- Critical workflows have automated tests.
- The application can be deployed and demonstrated independently.

## 10. Project Identity

**Project Name:** Sumoslop

**Project Type:** Fullstack SaaS / Cloud Infrastructure Platform

**Purpose:** Technical Assessment — Sumopod Internship

**Primary Focus:** Fullstack Engineering, Backend Development, Cloud Infrastructure, and Application Security.

**Development Philosophy:**

Build functional systems, prioritize engineering fundamentals, and demonstrate real understanding through working implementations rather than superficial feature replication.
