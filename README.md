# OO Full Stack Interview Challenge

This project is a simple full-stack application demonstrating a RESTful Go API with a React frontend.  
The backend exposes CRUD operations for seafood products stored in PostgreSQL, while the frontend provides a minimal UI to interact with the API.

The focus of this implementation is on clean architecture, clear separation of layers, and testability rather than UI complexity.

---

## What is implemented

- Go REST API with layered architecture (transport → service → storage)
- PostgreSQL database with schema initialization and seed data
- CRUD operations for products (create, list, update, delete)
- Filtering support on listing endpoint
- Integration tests for HTTP transport layer (real service + mocked storage)
- React frontend (Vite) consuming the API
- Docker & Docker Compose setup for local development
- Swagger/OpenAPI documentation

---

## Running the project

The project can be started with a single command using Docker Compose.

A helper command is provided in the Makefile:

```makefile
up:
	docker compose up -d
```
---

## Web application

After startup, the working frontend application is available at:

**http://localhost:5173/**

This page allows you to view, create, update, and delete products via the Go API.

---

## API Documentation

Swagger UI is available at:

**http://localhost:8080/swagger/index.html**