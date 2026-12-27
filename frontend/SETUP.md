# Frontend Environment Setup

## 1. Create Environment File

Create a `.env` file in the frontend directory:

```bash
cd frontend
cp .env.example .env
```

## 2. Configure Environment Variables

Edit the `.env` file with your settings:

```env
# Backend API Configuration
VITE_API_BASE_URL=http://localhost:8080

# Environment
VITE_ENV=development

# Feature Flags
VITE_ENABLE_GUEST_MODE=true
VITE_ENABLE_ANALYTICS=false
```

## 3. Environment Variables Explained

### VITE_API_BASE_URL
- **Development**: `http://localhost:8080`
- **Production**: `https://your-api-domain.com`
- **Staging**: `https://staging-api-domain.com`

### VITE_ENV
- `development` - Development mode with hot reload
- `production` - Production build
- `staging` - Staging environment

### Feature Flags
- `VITE_ENABLE_GUEST_MODE` - Enable/disable guest mode
- `VITE_ENABLE_ANALYTICS` - Enable/disable analytics tracking

## 4. Different Environments

### Development (.env)
```env
VITE_API_BASE_URL=http://localhost:8080
VITE_ENV=development
VITE_ENABLE_GUEST_MODE=true
VITE_ENABLE_ANALYTICS=false
```

### Production (.env.production)
```env
VITE_API_BASE_URL=https://api.taskscheduler.com
VITE_ENV=production
VITE_ENABLE_GUEST_MODE=true
VITE_ENABLE_ANALYTICS=true
```

### Staging (.env.staging)
```env
VITE_API_BASE_URL=https://staging-api.taskscheduler.com
VITE_ENV=staging
VITE_ENABLE_GUEST_MODE=true
VITE_ENABLE_ANALYTICS=false
```

## 5. Usage in Code

The environment variables are automatically available in your React components:

```javascript
import { API_BASE_URL } from './config.js';

// Use in fetch calls
fetch(`${API_BASE_URL}/users`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' }
});
```

## 6. Build Commands

### Development
```bash
npm run dev
```

### Production Build
```bash
npm run build
```

### Preview Production Build
```bash
npm run preview
```

## 7. Important Notes

- Environment variables must start with `VITE_` to be available in the browser
- The `.env` file is ignored by Git (see `.gitignore`)
- Never commit sensitive data to environment files
- Use `.env.example` as a template for required variables
