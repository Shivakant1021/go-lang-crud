📌 Go CRUD API with Gin

A simple RESTful CRUD API built using Golang and Gin framework, demonstrating GET, POST, PUT, DELETE operations with a clean folder structure.

This project is ideal for:

Learning Golang backend development

Understanding REST APIs in Go

Beginner to intermediate backend engineers

🚀 Features

REST API using Gin

CRUD operations (Create, Read, Update, Delete)

Clean folder structure

JSON request & response

In-memory data storage (for learning)

Easy to extend with Database, JWT, Docker

🏗 Project Structure
go-crud-api/
├── cmd/
│   └── server/
│       └── main.go        # Application entry point
├── internal/
│   ├── handlers/          # API logic
│   │   └── user.go
│   ├── routes/            # API routes
│   │   └── routes.go
│   └── models/            # Data models
│       └── user.go
├── go.mod
├── go.sum
└── README.md

⚙️ Prerequisites

Make sure you have the following installed:

Go (v1.20 or later)
👉 https://go.dev/dl/

Git

Postman or any API client (optional)

Check Go installation:

go version

📥 Clone the Repository
git clone https://github.com/<your-username>/go-crud-api.git
cd go-crud-api

▶️ How to Run the Project
Step 1: Install Dependencies
go mod tidy

Step 2: Run the Server
go run cmd/server/main.go


Server will start at:

http://localhost:8080

📡 API Endpoints

Base URL:

http://localhost:8080/api

🔹 Get All Users
GET /users

🔹 Create User
POST /users


Body (JSON):

{
  "id": "2",
  "name": "Mohit",
  "email": "mohit@gmail.com"
}

🔹 Update User
PUT /users/{id}


Example:

PUT /users/2


Body (JSON):

{
  "id": "2",
  "name": "Mohit Updated",
  "email": "mohit.updated@gmail.com"
}

🔹 Delete User
DELETE /users/{id}


Example:

DELETE /users/2

🧠 How It Works (Behind the Scenes)
Client (Postman / Frontend)
        ↓
      Routes
        ↓
     Handlers
        ↓
   In-memory Storage (slice)


Routes are defined in internal/routes

Business logic is inside internal/handlers

Data structure is defined using Go structs

Currently uses in-memory storage

Data resets when the server restarts

⚠️ Important Note

This project uses in-memory storage for learning purposes.

🔴 Data will be lost when the server restarts.

In production, this should be replaced with:

MongoDB

PostgreSQL

MySQL

🛣 Future Improvements

Add MongoDB / PostgreSQL

JWT Authentication

Request validation

Middleware (logging, auth)

Docker support

Kubernetes deployment

🧑‍💻 Author

Shivakant Singh
Full Stack Developer
📍 Ranchi, Jharkhand, India

GitHub: https://github.com/Shivakant1021
Portfolio: https://shivakant1021.github.io/portfolio/
