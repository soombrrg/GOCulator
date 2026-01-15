# 𝕲𝖔𝖈𝖚𝖑𝖆𝖙𝖔𝖗 (Goculator)

A high-performance, full-stack calculator application featuring a modern React frontend and a robust Go-based REST API. Designed as a professional portfolio piece to showcase expertise in full-stack development, containerization, and modern UI/UX design.

## 🏗️ Architecture

The project follows a modern three-tier architecture, fully containerized using Docker and orchestrated with Docker Compose.

```mermaid
graph TD
    User([User Browser])
    
    subgraph "Frontend Layer (Port 80)"
        Nginx[Nginx Reverse Proxy]
        React[React SPA - Vite/TS]
    end
    
    subgraph "Backend Layer (Port 8080)"
        Go[Go API - Echo Framework]
        Config[Configuration - godotenv]
    end
    
    subgraph "Data Layer (Port 5432)"
        Postgres[(PostgreSQL 17)]
    end

    User -->|HTTP| Nginx
    Nginx -->|Serves Static Files| React
    Nginx -->|Proxies /api| Go
    Go -->|GORM| Postgres
```

## 🚀 Key Features

- **Modern UI/UX**: Professional dark theme with cyan accents, 3D typography, and smooth transitions.
- **Dynamic History**: Interactive calculation history with real-time selection, deletion, and cross-session persistence.
- **API-First Design**: Fully documented RESTful API built for high throughput and reliability.
- **State-of-the-Art Containerization**: Production-ready Docker configuration with multi-stage builds and Nginx optimization.
- **Robustness**: Advanced frontend error handling and graceful degradation when backend services are offline.

## 🛠️ Technology Stack

### Frontend
- **React 18** & **TypeScript**: Component-based architecture with strict typing.
- **Vite**: Ultra-fast build tool and development server.
- **Axios**: Efficient API communication with request/response interception.
- **Vanilla CSS**: Custom styling following modern design systems (no bulky frameworks).

### Backend
- **Go (Golang)**: High-concurrency backend service.
- **Echo Framework**: High-performance, minimalist web framework.
- **GORM**: Type-safe ORM for PostgreSQL interaction.
- **PostgreSQL 17**: Relational database for persistent storage.

### DevOps & Infrastructure
- **Docker & Docker Compose**: Seamless environment orchestration.
- **Nginx**: Serving as a static file server and reverse proxy for the API.
- **Multi-stage Builds**: Minimized container footprint for production.

## 🚦 Getting Started

### Prerequisites
- Docker and Docker Compose installed on your system.

### Installation & Launch
1. Clone the repository.
2. From the root directory, run:
   ```bash
   docker compose up --build
   ```
3. Access the application at:
   - **Frontend**: [http://localhost](http://localhost)
   - **Backend API**: [http://localhost:8080/api/v1](http://localhost:8080/api/v1)

## 📡 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/calculations` | Retrieve calculation history |
| `POST` | `/api/v1/calculations` | Perform and save a new calculation |
| `GET` | `/api/v1/calculations/:id` | Get details of a specific calculation |
| `PATCH` | `/api/v1/calculations/:id` | Update an existing calculation expression |
| `DELETE` | `/api/v1/calculations/:id` | Remove a calculation from history |

