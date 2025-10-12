# Environment Variables Setup

## Required Environment Variables

Create a `.env.local` file in the root directory of your Next.js project with the following variables:

```bash
# API Configuration
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080

# Basic Authentication Credentials
NEXT_PUBLIC_API_USERNAME=rest-admin
NEXT_PUBLIC_API_PASSWORD=test
```

## Environment File Location

```
/root/course-registration-system/workflow-bpmn-modeler-nextjs/
├── .env.local          ← Create this file
├── package.json
├── next.config.ts
└── src/
```

## Environment Variables Explained

### `NEXT_PUBLIC_API_BASE_URL`
- **Purpose**: Base URL for your API endpoints
- **Default**: `http://localhost:8080`
- **Usage**: Used in all hooks for API calls

### `NEXT_PUBLIC_API_USERNAME`
- **Purpose**: Username for basic authentication
- **Default**: `rest-admin`
- **Usage**: Combined with password for Basic Auth

### `NEXT_PUBLIC_API_PASSWORD`
- **Purpose**: Password for basic authentication
- **Default**: `test`
- **Usage**: Combined with username for Basic Auth

## How Basic Authentication Works

The hooks automatically create Basic Auth headers using:

```typescript
const credentials = btoa(`${API_USERNAME}:${API_PASSWORD}`);
const authHeader = `Basic ${credentials}`;
```

This creates a Base64-encoded string of `rest-admin:test` for authentication.

## Security Notes

- **Never commit `.env.local`** to version control
- **Add `.env.local`** to your `.gitignore`
- **Use `.env.example`** to document required variables
- **Change default credentials** in production

## Testing the Setup

After creating the `.env.local` file:

1. **Restart your development server**:
   ```bash
   npm run dev
   ```

2. **Test API calls** in your browser console:
   ```javascript
   console.log('API Base URL:', process.env.NEXT_PUBLIC_API_BASE_URL);
   console.log('API Username:', process.env.NEXT_PUBLIC_API_USERNAME);
   ```

3. **Check network requests** in browser DevTools to verify Basic Auth headers are being sent.

## Production Configuration

For production, update your environment variables:

```bash
# Production example
NEXT_PUBLIC_API_BASE_URL=https://your-api-domain.com
NEXT_PUBLIC_API_USERNAME=your-production-username
NEXT_PUBLIC_API_PASSWORD=your-production-password
```

## Troubleshooting

### Common Issues:

1. **Environment variables not loading**:
   - Restart your development server
   - Check file is named `.env.local` (not `.env`)
   - Verify file is in project root

2. **Authentication errors**:
   - Verify username and password are correct
   - Check API server is running
   - Verify API endpoint URLs

3. **CORS issues**:
   - Ensure API server allows your frontend domain
   - Check API server CORS configuration
