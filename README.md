# Fiber Notes API

A simple REST API for managing notes built with **Go** and **Fiber**.

This project is designed to practice the basics of Fiber:

- building a REST API
- routing
- handlers
- middleware
- error handling
- simple folder-based architecture
- in-memory storage

## Features

- Create a note
- List all notes
- Retrieve a note by ID
- Update a note
- Delete a note

## Tech Stack

- **Go**
- **Fiber v3**
- **In-memory storage**
- **Logger middleware**
- **Recover middleware**

## Project Structure

fiber-notes/
├── go.mod
├── main.go
├── handlers/
│ └── note_handler.go
├── middleware/
│ └── logger.go
├── models/
│ └── note.go
├── routes/
│ └── note_routes.go
└── storage/
└── memory.go

## Installation

### 1. Clone the project

git clone https://github.com/YOUR-USERNAME/fiber-notes.git
cd fiber-notes

### 2. Install dependencies

go mod tidy

### 3. Run the server

go run .

The server starts on:

http://localhost:3000

## Root Response

### Request

GET /

### Response

{
"message": "fiber-notes API",
"status": "ok"
}

---

# Endpoints

## 1. List notes

### Request

GET /api/notes/

### Example with curl

curl http://localhost:3000/api/notes/

### Response

{
"data": []
}

---

## 2. Get a note by ID

### Request

GET /api/notes/:id

### Example

curl http://localhost:3000/api/notes/1

### Success response

{
"data": {
"id": 1,
"title": "My first note",
"body": "Hello Fiber",
"created_at": "2026-03-16T10:00:00Z",
"updated_at": "2026-03-16T10:00:00Z"
}
}

### Error response

{
"error": "note not found"
}

---

## 3. Create a note

### Request

POST /api/notes/
Content-Type: application/json

### Body

{
"title": "My first note",
"body": "Hello Fiber"
}

### Example with curl

curl -X POST http://localhost:3000/api/notes/ \
 -H "Content-Type: application/json" \
 -d '{"title":"My first note","body":"Hello Fiber"}'

### Response

{
"message": "note created",
"data": {
"id": 1,
"title": "My first note",
"body": "Hello Fiber",
"created_at": "2026-03-16T10:00:00Z",
"updated_at": "2026-03-16T10:00:00Z"
}
}

---

## 4. Update a note

### Request

PUT /api/notes/:id
Content-Type: application/json

### Body

{
"title": "Updated note",
"body": "Updated content"
}

### Example with curl

curl -X PUT http://localhost:3000/api/notes/1 \
 -H "Content-Type: application/json" \
 -d '{"title":"Updated note","body":"Updated content"}'

### Response

{
"message": "note updated",
"data": {
"id": 1,
"title": "Updated note",
"body": "Updated content",
"created_at": "2026-03-16T10:00:00Z",
"updated_at": "2026-03-16T10:05:00Z"
}
}

---

## 5. Delete a note

### Request

DELETE /api/notes/:id

### Example with curl

curl -X DELETE http://localhost:3000/api/notes/1

### Response

{
"message": "note deleted"
}

---

# Basic Validation

The API already checks a few basic cases:

- invalid `id`
- invalid JSON body
- empty `title`
- note not found

## Example error

{
"error": "title is required"
}

---

# Middleware

## Logger

The project includes a simple logging middleware that prints:

- HTTP method
- path
- execution time
- status code

## Recover

The `recover` middleware prevents a panic from crashing the server.

---

# Storage

Notes are currently stored **in memory**.

This means:

- data is lost when the server restarts
- no database is used yet

This is intentional to keep the project simple and educational.

---

# Project Goal

This project is meant to help learn:

- REST API structure in Go
- using Fiber
- separation of concerns:
  - `routes`
  - `handlers`
  - `models`
  - `storage`
  - `middleware`

---

# Possible Improvements

Here are a few ways to extend the project:

- add SQLite or PostgreSQL
- add unit tests
- add more advanced validation
- add a `RequestID` middleware
- add pagination
- add JWT authentication
- dockerize the application

---

# Useful Commands

## Run the project

go run .

## Format the code

go fmt ./...

## Check the project

go vet ./...

## Run tests

go test ./...

---

# Author

Project created to practice **Go** and **Fiber** through a small notes REST API.
