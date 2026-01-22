# Alpha Stock

Alpha Stock is a comprehensive stock application designed to provide insights and data visualization for stock market investments.

## Tech Stack

### Frontend

- **Framework**: Vue 3 (Composition API)
- **Language**: TypeScript
- **Build Tool**: Vite
- **Styling**: Tailwind CSS
- **Testing**: Vitest
- **Package Manager**: pnpm

### Backend

- **Language**: Go (Golang)
- **Framework**: Gin (Web Framework)
- **ORM**: GORM
- **Database**: PostgreSQL
- **Configuration**: godotenv

## Architecture

### Frontend

The frontend follows a **Modular Architecture** located in `src/modules`. Each feature (e.g., `stocks`) is encapsulated within its own module, containing its specific components, views, and adapters. This promotes separation of concerns and scalability.

### Backend

The backend implements a **Layered Architecture**:

- **Controllers** (`controllers/`): Handle HTTP requests and responses.
- **Services** (`services/`): Contain business logic.
- **Models** (`models/`): Define data structures and database schemas.
- **Routes** (`routes/`): Define API endpoints.
- **DB** (`db/`): Manage database connections and configurations.

## Getting Started

### Prerequisites

- Go 1.24+
- Node.js & pnpm
- PostgreSQL database

### Running the Backend

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```
2. Ensure you have a `.env` file configured with your database credentials and server port.
3. Install dependencies:
   ```bash
   go mod download
   ```
4. Run the server:
   ```bash
   go run main.go
   ```

### Running the Frontend

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```
2. Install dependencies:
   ```bash
   pnpm install
   ```
3. Start the development server:
   ```bash
   pnpm run dev
   ```

## Making Changes

- **Frontend**: To add a new feature, create a new directory in `src/modules/` or extend an existing one.

- **Backend**: Implement new business logic in `services/`, expose it via `controllers/`, and register the new endpoint in `routes/`.
