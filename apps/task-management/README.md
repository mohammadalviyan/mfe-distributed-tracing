# Task Management with Sentry Distributed Tracing

A React 18+ TypeScript application demonstrating distributed tracing with Sentry. This frontend seamlessly integrates with the backend API to provide end-to-end trace visibility across the entire stack.

## 🎯 Key Features

### Distributed Tracing Implementation
- **Automatic Trace Propagation**: Headers automatically added to all API calls
- **Performance Monitoring**: Component render times and API call durations
- **User Interaction Tracking**: Traces for clicks, form submissions, and navigation
- **Error Boundaries**: Comprehensive error catching with Sentry integration
- **Real-time Search**: Debounced search with performance tracking

## 🏗️ Architecture

```
src/
├── components/          # React components with CSS modules
│   ├── TaskList/       # Main task list display
│   ├── TaskItem/       # Individual task item
│   ├── TaskForm/       # Create task form
│   ├── TaskFilter/     # Search and filter controls
│   ├── TaskStats/      # Statistics display
│   └── ErrorBoundary/  # Error handling component
├── hooks/              # Custom React hooks
│   ├── useTasks.ts     # Task state management
│   ├── useDebounce.ts  # Debounce utility
│   └── useSentry.ts    # Sentry context hooks
├── services/           # External services
│   ├── api.ts          # API client with tracing
│   └── sentry.ts       # Sentry configuration
├── types/              # TypeScript definitions
│   └── task.ts         # Task interfaces
└── utils/              # Utility functions
    └── tracing.ts      # Tracing helpers
```

## 🔍 Tracing Features

### 1. **Automatic Header Propagation**
```typescript
// Every API call automatically includes trace headers
headers.set('sentry-trace', traceHeader);
headers.set('baggage', baggage);
```

### 2. **Performance Monitoring**
- API call durations
- Component render times
- Slow request detection (>200ms)
- User interaction timing

### 3. **Transaction Types**
- `navigation` - Page loads
- `user.interaction` - Clicks and form submissions
- `http.client` - API calls
- `react.component` - Component renders

### 4. **Custom Spans**
```typescript
startSpan('task.fetch', 'Fetch tasks list', async (span) => {
  // Your async operation
  span?.setData('tasks.count', tasks.length);
});
```

## 🚀 Getting Started

### Prerequisites
- Node.js 18+
- npm or pnpm
- Sentry account with project DSN

### Installation

1. **Install dependencies**
```bash
npm install
```

2. **Configure environment**
```bash
cp .env.example .env.development
# Add your Sentry DSN to .env.development
```

3. **Start development server**
```bash
npm run dev
```

The app will be available at `http://localhost:5173`

### Docker Development

```bash
# Start all services
docker-compose up

# Frontend only
docker-compose up frontend
```

## 📡 API Integration

### Trace Propagation Flow
```
User Action (Click/Type)
    ↓
React Component (Start Transaction)
    ↓
API Service (Add Trace Headers)
    ↓
HTTP Request with Headers:
    - sentry-trace: [trace-id]-[span-id]-[sampled]
    - baggage: sentry-trace_id=[trace-id],...
    ↓
Backend Continues Trace
    ↓
Response with Trace Headers
    ↓
Frontend Links Response to Original Transaction
```

### Example Traced API Call
```typescript
// Automatic tracing wrapper
const response = await tracedFetch(
  url,
  options,
  'http.client',
  'GET /api/tasks'
);

// Headers automatically added:
// sentry-trace: 12345678901234567890123456789012-1234567890123456-1
// baggage: sentry-trace_id=12345678901234567890123456789012
```

## 🎨 Component Features

### TaskList
- Batch operations with selection
- Optimistic updates
- Loading states per item
- Inline editing

### TaskForm
- Character count limits
- Validation with error messages
- Loading state during creation
- Auto-clear on success

### TaskFilter
- Debounced search (300ms)
- Status filtering
- Pagination controls
- Result count display

### TaskStats
- Real-time statistics
- Completion percentage
- Visual progress bar
- Auto-refresh every 30 seconds

## 🔧 Configuration

### Sentry Options
```typescript
{
  dsn: 'your-dsn',
  environment: 'development',
  tracesSampleRate: 1.0,  // 100% in dev
  integrations: [
    new BrowserTracing({
      tracePropagationTargets: ['localhost', /^https:\/\/yourapi\.com/],
    }),
  ],
}
```

### Environment Variables
```
VITE_API_URL=http://localhost:8080
VITE_SENTRY_DSN=https://xxx@sentry.io/xxx
VITE_SENTRY_ENVIRONMENT=development
VITE_SENTRY_RELEASE=1.0.0
```

### Sampling Rates
- Development: 100%
- Staging: 10%
- Production: 1%

## 📊 Performance Optimizations

1. **React.memo** on list items
2. **Debounced search** input
3. **Optimistic updates** for better UX
4. **Virtual scrolling** ready (for large lists)
5. **Abort controllers** for cancelled requests

## 🐛 Error Handling

### Error Boundaries
- Component-level error catching
- Fallback UI with reload option
- Automatic Sentry reporting
- Stack traces in development

### API Error Handling
```typescript
try {
  await api.createTask(data);
} catch (error) {
  if (error instanceof ApiError) {
    // Handle specific API errors
  }
  // Automatically reported to Sentry
}
```

## 🧪 Testing Tracing

### 1. **View Traces in Sentry**
- Make any action in the app
- Go to Sentry Performance dashboard
- Find your trace by transaction name
- Click to see the full trace tree

### 2. **Verify Header Propagation**
- Open Network tab in DevTools
- Look for API requests
- Check request headers for `sentry-trace`
- Check response headers for backend trace

### 3. **Test Error Tracking**
```javascript
// Simulate an error
throw new Error('Test error for Sentry');
```

## 📈 Monitoring Dashboard

In your Sentry dashboard, you can monitor:
- **Transaction duration** (p50, p95, p99)
- **API endpoint performance**
- **User interaction metrics**
- **Error rates and types**
- **Trace waterfall views**

## 🚢 Production Build

### Build for Production
```bash
npm run build
```

### Docker Production Build
```bash
docker build -t task-management:latest .
```

### Nginx Configuration
The production build includes:
- Gzip compression
- Static asset caching
- SPA fallback routing
- API proxy with trace headers

## 🔒 Security Considerations

- Environment variables not exposed in build
- CORS properly configured
- XSS protection via React
- Input validation on all forms
- Sanitized error messages

## 📝 Best Practices

1. **Always use traced API calls**
2. **Add meaningful span descriptions**
3. **Set appropriate transaction names**
4. **Include relevant span data**
5. **Handle errors gracefully**
6. **Test with Sentry debug mode**

## 🤝 Contributing

1. Maintain tracing on new features
2. Add performance marks for slow operations
3. Test error scenarios
4. Update types when adding fields
5. Follow the existing component patterns

## 📄 License

MIT License - see LICENSE file for details