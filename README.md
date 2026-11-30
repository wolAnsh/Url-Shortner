# Url-Shortner

A high-performance, robust, and scalable URL Shortener service built with **Go (Golang)**, **Echo framework**, **Base62 encoding**, and **MongoDB**.

Designed with clean architecture principles, featuring automated TTL index cleanup, URL validation, and duplicate detection.

---

## 🚀 Features

- **Base62 Encoding**: Short, clean, deterministic URL hashing using Base62 (`[0-9a-zA-Z]`).
- **Clean Architecture**: Decoupled layers (Handlers, Services, Repositories, Database).
- **Duplicate Prevention**: Efficiently re-uses existing short codes if a URL has already been shortened.
- **URL Validation**: Guarantees that only valid, safe `http` and `https` schemes are accepted.
- **MongoDB TTL Expiration**: Automatic document lifecycle management via MongoDB TTL indexes.
- **Graceful Configuration**: Loads configuration from `.env` or falls back to system environment variables and sensible defaults.
- **Comprehensive Test Suite**: Unit-tested Base62 encoder, business logic, and HTTP endpoints.

---

## 📐 Architecture & System Design

```mermaid
graph TD
    Client["Client / Browser"] -->|HTTP Request| Server["Go Echo Web Server"]
    Server -->|Validation & Logic| Service["URL Service"]
    Service -->|Base62 Encoding| Base62["Base62 Engine"]
    Service -->|Data Access| Repo["URL Repository"]
    Repo -->|Persist / Query| Mongo[("MongoDB Database")]
    Server -->|301 Redirect| Client
```

### Request Flow
1. **Shorten URL (`POST /api/v1/short`)**: The server validates the URL, checks for existing entries, increments the ID counter, encodes it to Base62, stores it in MongoDB, and returns the shortened key.
2. **Redirect (`GET /:redirect`)**: The server extracts the short key, decodes it to find the document in MongoDB, and issues an HTTP `301 Moved Permanently` redirect to the original destination.

---

## 🛠️ Tech Stack

- **Language:** Go (1.22+)
- **Web Framework:** Echo (`github.com/labstack/echo`)
- **Database:** MongoDB (`go.mongodb.org/mongo-driver`)
- **Environment Management:** `godotenv`

---

## 📋 API Reference

### 1. Health Check
Checks if the service is running.
- **Endpoint:** `GET /api/v1/health`
- **Response:**
  ```json
  {
    "ok": true,
    "message": "service is healthy"
  }
  ```

### 2. Shorten URL
Generates a short URL key for a given destination URL.
- **Endpoint:** `POST /api/v1/short`
- **Payload:**
  ```json
  {
    "original": "https://github.com/wolAnsh/Url-Shortner"
  }
  ```
- **Response (`200 OK`):**
  ```json
  {
    "short": "1",
    "original": "https://github.com/wolAnsh/Url-Shortner"
  }
  ```

### 3. Get Original URL
Retrieves the original destination URL without redirecting.
- **Endpoint:** `POST /api/v1/original`
- **Payload:**
  ```json
  {
    "short": "1"
  }
  ```
- **Response (`200 OK`):**
  ```json
  {
    "short": "1",
    "original": "https://github.com/wolAnsh/Url-Shortner"
  }
  ```

### 4. Redirect
Redirects the client to the original URL.
- **Endpoint:** `GET /:redirect`
- **Example:** `GET http://localhost:8080/1`
- **Response:** `301 Moved Permanently` with `Location: https://github.com/wolAnsh/Url-Shortner`

---

## ⚙️ Environment Variables

Copy `.env.example` to `.env` or set the following environment variables:

| Variable | Description | Default |
| :--- | :--- | :--- |
| `MONGO_URL` | MongoDB connection URI | `mongodb://localhost:27017` |
| `DB_NAME` | Database name | `url_shortener_db` |
| `COLLECTION_NAME` | MongoDB collection name | `urls` |
| `PORT` | HTTP server port | `8080` |

---

## 🏃 Getting Started

### Prerequisites
- Go 1.22+ installed
- MongoDB running locally or accessible via URI

### Installation & Run

1. **Clone the repository:**
   ```bash
   git clone https://github.com/wolAnsh/Url-Shortner.git
   cd Url-Shortner
   ```

2. **Configure environment:**
   ```bash
   cp .env.example .env
   ```

3. **Install dependencies:**
   ```bash
   go mod download
   ```

4. **Run the server:**
   ```bash
   go run cmd/main.go
   ```

5. **Run tests:**
   ```bash
   go test -v ./...
   ```

---

## 🧪 Testing and Load Scripts

- **Bash Script (`callapi.sh`):** Sends batch requests using `curl`.
  ```bash
  chmod +x callapi.sh
  ./callapi.sh
  ```
- **PowerShell Script (`callapi.ps1`):** Sends batch requests on Windows PowerShell.
  ```powershell
  .\callapi.ps1
  ```

---

## 👤 Author

- **Anshu Kumar** ([@wolAnsh](https://github.com/wolAnsh))
