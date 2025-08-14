# MFE Application - BRI

## Architecture Overview

This is a Micro Frontend (MFE) application with multiple backend services and frontend applications.

## Structure

```
mfe-app/
├── README.md
├── docker-compose.yml          # Orchestrate all services
├── .gitignore
├── package.json               # Root package.json for scripts
├── docs/                      # Documentation
│   ├── architecture.md
│   ├── deployment.md
│   └── api-specs/
├── scripts/                   # Build & deployment scripts
│   ├── build-all.sh
│   ├── deploy.sh
│   └── dev-setup.sh
├── configs/                   # Shared configurations
│   ├── nginx/                 # Reverse proxy configs
│   ├── webpack/               # Shared webpack configs
│   └── eslint/                # Shared linting configs
├── services/                  # Backend services
│   ├── user-service/         # Node.js/Express
│   ├── auth-service/         # Go/Gin
│   ├── task-service/         # Python/FastAPI
│   ├── notification-service/ # Java/Spring Boot
│   └── api-gateway/          # API Gateway (Kong/Nginx)
├── apps/                     # Frontend applications
│   ├── shell/                # Main shell app (React)
│   ├── user-profile/         # User profile MFE (React)
│   ├── task-management/      # Task management MFE (Vue.js)
│   ├── dashboard/           # Dashboard MFE (Angular)
│   └── shared/              # Shared components/utilities
│       ├── components/
│       ├── utils/
│       └── types/
└── infrastructure/           # Infrastructure as Code
    ├── kubernetes/
    ├── terraform/
    └── monitoring/
```

## Key Benefits

1. **Technology Diversity**: Each service can use different tech stack
2. **Independent Deployment**: Each MFE can be deployed independently
3. **Team Autonomy**: Different teams can work on different MFEs
4. **Scalability**: Scale individual services based on demand
5. **Fault Isolation**: Failure in one MFE doesn't affect others

## Getting Started

```bash
# Install dependencies for all apps
npm run install:all

# Start all services in development
npm run dev:all

# Build all applications
npm run build:all
```
