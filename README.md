# TaskScheduler
Task Scheduler is a web app that keeps your tasks and meetings side by side. Add tasks with an optional countdown that sounds an alarm when time is up, and plan your meetings on a month calendar next to them. Everything lives in a workspace, so you can keep projects separate, or invite people by email to share the same tasks and calendar.

## Running the Project

### Prerequisites
- **Go 1.25.7** installed
- **Node.js** and **npm** installed
- **PostgreSQL** running on localhost:5432

### Backend Setup

1. **Set up the database**
   ```bash
   # Create the database in PostgreSQL
   createdb taskscheduler

   # Run the setup script
   psql -U postgres -d taskscheduler -f backend/setup.sql
   ```

2. **Install dependencies**
   ```bash
   cd backend
   go mod download
   ```

3. **Run the backend**
   ```bash
   go run cmd/rest_api/main.go
   ```
   The backend will start on `http://localhost:8080`

### Frontend Setup

1. **Create environment file**
   ```bash
   cd frontend
   cp .env.example .env
   ```

2. **Install dependencies**
   ```bash
   npm install
   ```

3. **Run the frontend**
   ```bash
   npm run dev
   ```
   The frontend will start on `http://localhost:5173`

### Configuration

**Backend** (`backend/configs/dev.env`):
- Database: `taskscheduler` (user: `postgres`, password: `<your DB_PASSWORD>`)
- Server: `localhost:8080`
- `JWT_SECRET`: a long random value (required, the server won't start without it)

**Frontend** (`frontend/.env`):
- API URL: `http://localhost:8080`
