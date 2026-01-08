# FINGO – Digital Banking Backend API

FINGO is a backend REST API for a simple digital banking system.  
This project is built as a portfolio to demonstrate backend development skills using Go, PostgreSQL, and Docker.

The API supports user authentication, account management, and financial transactions such as deposits and balance transfers with transactional consistency.

---

## 🚀 Features

- User registration & login (JWT authentication)
- Get & update user profile
- Create and manage bank accounts
- Deposit balance
- Transfer balance between accounts (atomic transaction)
- PostgreSQL database with migration on startup

---

## 🛠 Tech Stack

- **Language**: Go
- **Framework**: Gin
- **Database**: PostgreSQL
- **ORM**: GORM
- **Authentication**: JWT
- **Containerization**: Docker & Docker Compose

---

Request Flow:
Client → Router → Handler → Service → Repository → Database

## 🎯 Purpose

This project was built as a backend portfolio to demonstrate:
- Clean layered architecture
- Transaction handling in PostgreSQL
- REST API design using Go
- Dockerized development workflow


## 🧱 Architecture

This project uses **Layered Architecture** to separate concerns and keep the codebase maintainable.


## 🚀 How to Run

### Using Docker (Recommended)

```bash
docker-compose up -d



```md
> Note: This project is designed to run inside Docker network.
> Running the API directly with `go run` requires adjusting the DB_HOST to `localhost`
