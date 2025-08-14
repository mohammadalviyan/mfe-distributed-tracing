#!/bin/bash

# Task Management Frontend Setup Script
echo "🚀 Setting up Task Management Frontend with Sentry Tracing"

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "❌ Node.js is required but not installed. Please install Node.js 18+ first."
    exit 1
fi

# Check Node version
NODE_VERSION=$(node -v | cut -d'v' -f2 | cut -d'.' -f1)
if [ "$NODE_VERSION" -lt 18 ]; then
    echo "❌ Node.js 18+ is required. Current version: $(node -v)"
    exit 1
fi

echo "✅ Node.js version: $(node -v)"

# Install dependencies
echo "📦 Installing dependencies..."
npm install

# Check if .env.development exists
if [ ! -f ".env.development" ]; then
    echo "❌ .env.development file not found"
    exit 1
fi

# Check if Sentry DSN is configured
SENTRY_DSN=$(grep "VITE_SENTRY_DSN=" .env.development | cut -d'=' -f2)
if [ -z "$SENTRY_DSN" ]; then
    echo "⚠️  Sentry DSN not configured in .env.development"
    echo "📝 Please add your Sentry DSN to .env.development:"
    echo "   VITE_SENTRY_DSN=https://your-dsn@sentry.io/project-id"
    echo ""
    echo "🔗 Get your DSN from: https://sentry.io/settings/projects/"
    echo ""
    read -p "Would you like to continue without Sentry? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi

# Type check
echo "🔍 Running type check..."
npm run type-check

if [ $? -ne 0 ]; then
    echo "❌ Type check failed. Please fix TypeScript errors first."
    exit 1
fi

echo "✅ Setup complete!"
echo ""
echo "🎯 Next steps:"
echo "1. Configure Sentry DSN in .env.development (if not done)"
echo "2. Start the development server: npm run dev"
echo "3. Open http://localhost:5173 in your browser"
echo "4. Create tasks to generate traces"
echo "5. View traces in your Sentry dashboard"
echo ""
echo "🔧 Backend API should be running on http://localhost:8080"
