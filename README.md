<div align="center">

# 🗄️ SQLite REST API

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Framework-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![GORM](https://img.shields.io/badge/GORM-v2-00ADD8?style=for-the-badge&logo=go&logoColor=white)

REST API built with **Go + Gin + GORM** connected to an existing **SQLite** database.

</div>

---

## 📋 Overview

This project is a REST API service that exposes endpoints for an existing SQLite database containing banking-related data including customer (nasabah), branch, credit (kredit), and product information.

## 🚀 Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22+ |
| Framework | Gin v1.9 |
| ORM | GORM v2 |
| Database | SQLite |
| Architecture | Layered (Handler → Service → Repository) |

## 📁 Project Structure

```
soal-sql-api/
├── cmd/server/          # Entry point
├── internal/
│   ├── config/          # Environment config
│   ├── database/        # Database connection
│   ├── model/           # Database models
│   ├── repository/      # Database queries
│   ├── service/         # Business logic
│   ├── handler/         # HTTP handlers
│   └── router/          # Route definitions
└── pkg/
    └── response/        # JSON response helper
```

## 🔌 API Endpoints

### Nasabah (Customer)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/nasabah` | Get all customers |
| GET | `/api/v1/nasabah/:cif` | Get customer by CIF |
| POST | `/api/v1/nasabah` | Create customer |
| PUT | `/api/v1/nasabah/:cif` | Update customer |
| DELETE | `/api/v1/nasabah/:cif` | Delete customer |

### Branch

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/branch` | Get all branches |
| GET | `/api/v1/branch/:code` | Get branch by code |

### Kredit (Credit)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/kredit` | Get all credits |
| GET | `/api/v1/kredit/kontrak/:no_kontrak` | Get credit by contract number |
| GET | `/api/v1/kredit/cif/:cif` | Get credits by CIF |
| POST | `/api/v1/kredit` | Create credit |
| PUT | `/api/v1/kredit/:no_kontrak` | Update credit |
| DELETE | `/api/v1/kredit/:no_kontrak` | Delete credit |

### Product

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/product` | Get all products |
| GET | `/api/v1/product/:code` | Get product by code |

## ⚙️ Getting Started

### Prerequisites
- Go 1.22+
- SQLite database file

### Installation

**1. Clone repository**
```bash
git clone https://github.com/FathihAkbar/sqllite-Endpoint.git
cd sqllite-Endpoint
```

**2. Setup environment**
```bash
cp .env.example .env
# Edit DB_PATH sesuai lokasi file SQLite kamu
```

**3. Run server**
```bash
go run cmd/server/main.go
```

Server berjalan di `http://localhost:8080`

## 📝 Response Format

Success:
```json
{
    "status_code": 200,
    "data": []
}
```

Not Found:
```json
{
    "status_code": 404,
    "data": "data not found"
}
```

## 🔑 Key Features

- ✅ Full CRUD for Nasabah & Kredit
- ✅ Read-only endpoints for Branch & Product (master data)
- ✅ Connected to existing SQLite database
- ✅ Consistent JSON response format
- ✅ Layered architecture

## 👨‍💻 Author

**Fathih Akbar** — Junior AI Engineer