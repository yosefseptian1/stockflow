# StockFlow — Inventory & Sales Order Management System

Full-stack inventory and sales order management application built with **Go (Echo + pgx)**, **PostgreSQL**, and **React + TypeScript (Vite)**.

--------------------------------------------------------------------

## Quick Start (≤ 5 Minutes)

### Option A: Run All Services via Docker Compose (Recommended)
Frontend : http://localhost:5173
Backend : http://localhost:8080

To reset the database back to its initial seed state at any time, run docker compose down -v && docker compose up --build.

## bash
docker compose up --build

--------------------------------------------------------------------

### API Examples (curl)

## Product

1. Create Product

curl --location 'http://localhost:8080/api/products' \
--header 'Content-Type: application/json' \
--data '{
    "sku": "BTB",
    "name": "BOTTLE 4",
    "price": 50000
}'

2. List Products

curl --location 'http://localhost:8080/api/products?page=2&limit=1&search='

3. Update Product

curl --location --request PUT 'http://localhost:8080/api/products/29' \
--header 'Content-Type: application/json' \
--data '{
    "sku": "BTLC",
    "name": "BOTTLE",
    "price": 50000,
    "stock": 1000
}'

4. Delete Product

curl --location --request DELETE 'http://localhost:8080/api/products/33'

5. Insert Stock Product

curl --location 'http://localhost:8080/api/products/30/stock' \
--header 'Content-Type: application/json' \
--data '{
    "type": "in",
    "qty": 10,
    "note": "Supplier restock"
}'

6. Detail Movement Product

curl --location 'http://localhost:8080/api/products/30/movements'

## Sales Orders

1. Sales Order

curl --location 'http://localhost:8080/api/orders' \
--header 'Content-Type: application/json' \
--data '{
    "customer": "PT INOE",
    "items": [
        {
            "sku": "SKU-002",
            "qty": 10
        }
    ]
}'

2. Cancel Order

curl --location --request POST 'http://localhost:8080/api/orders/{id}/cancel'

3. Detail Order

curl --location 'http://localhost:8080/api/orders/{id}'

--------------------------------------------------------------------

### Design Decision

# Transaction & Race Condition
1. Stock adjustment for concurrency safety im using FOR UPDATE to lock row table product
2. SQL conditional guard when updating stock `where stock + $1 >= 0` to guarantee stock can never become negative
3. Cancellation order when get data product using FOR UPDATE to preventing crash condition between cancel and order when it running at same time

# What I would improve
1. Create API endpoint /api/dashboard/summary so when open the page summary performance remain fast especially when the data growth much more
2. Create header key like `order-key` to prevent duplicate orders, especially when there's issue on client network

--------------------------------------------------------------------

### Design Decision
1. Database Schema, Migrations & Seed Data (0.5 hours)
2. Backend - Go Echo (4 hours)
3. Frontend - Vite + React + TypeScript, API Integration (2 hours)
4. Unit Testing (1.5 hours)