# Flowable API Environment Setup

This guide explains how to configure environment variables for the Flowable API integration.

## Required Environment Variables

Create a `.env.local` file in your project root with the following variables:

```bash
# Flowable API Configuration
NEXT_PUBLIC_FLOWABLE_API_BASE_URL=http://localhost:8090
NEXT_PUBLIC_FLOWABLE_USERNAME=admin
NEXT_PUBLIC_FLOWABLE_PASSWORD=admin
```

## Setup Instructions

### 1. Create Environment File

Create a `.env.local` file in your project root:

```bash
# In your project root directory
touch .env.local
```

### 2. Add Configuration

Add the following content to `.env.local`:

```bash
# Flowable Server Configuration
NEXT_PUBLIC_FLOWABLE_API_BASE_URL=http://localhost:8090
NEXT_PUBLIC_FLOWABLE_USERNAME=admin
NEXT_PUBLIC_FLOWABLE_PASSWORD=admin

# Optional: Alternative token-based auth
# NEXT_PUBLIC_FLOWABLE_TOKEN=your_jwt_token_here
```

### 3. Update for Your Environment

Replace the values with your actual Flowable server configuration:

- **NEXT_PUBLIC_FLOWABLE_API_BASE_URL**: Your Flowable server URL (default: `http://localhost:8090`)
- **NEXT_PUBLIC_FLOWABLE_USERNAME**: Your Flowable username (default: `admin`)
- **NEXT_PUBLIC_FLOWABLE_PASSWORD**: Your Flowable password (default: `admin`)

## Authentication Methods

The application supports two authentication methods:

### Method 1: Basic Authentication (Recommended)
```bash
NEXT_PUBLIC_FLOWABLE_USERNAME=your_username
NEXT_PUBLIC_FLOWABLE_PASSWORD=your_password
```

### Method 2: Token-based Authentication
```bash
NEXT_PUBLIC_FLOWABLE_TOKEN=your_jwt_token_here
```

## Security Notes

⚠️ **Important Security Considerations:**

1. **Never commit `.env.local` to version control** - it contains sensitive credentials
2. **Use different credentials for production** - don't use default admin/admin in production
3. **Consider using environment-specific files**:
   - `.env.local` - Local development
   - `.env.development` - Development environment
   - `.env.production` - Production environment

## Production Configuration

For production deployment, set these environment variables in your deployment platform:

### Vercel
```bash
# In Vercel dashboard or CLI
vercel env add NEXT_PUBLIC_FLOWABLE_API_BASE_URL
vercel env add NEXT_PUBLIC_FLOWABLE_USERNAME
vercel env add NEXT_PUBLIC_FLOWABLE_PASSWORD
```

### Docker
```bash
# In your docker-compose.yml or Dockerfile
ENV NEXT_PUBLIC_FLOWABLE_API_BASE_URL=https://your-flowable-server.com
ENV NEXT_PUBLIC_FLOWABLE_USERNAME=your_prod_username
ENV NEXT_PUBLIC_FLOWABLE_PASSWORD=your_prod_password
```

### Kubernetes
```yaml
# In your deployment.yaml
env:
- name: NEXT_PUBLIC_FLOWABLE_API_BASE_URL
  value: "https://your-flowable-server.com"
- name: NEXT_PUBLIC_FLOWABLE_USERNAME
  valueFrom:
    secretKeyRef:
      name: flowable-secrets
      key: username
- name: NEXT_PUBLIC_FLOWABLE_PASSWORD
  valueFrom:
    secretKeyRef:
      name: flowable-secrets
      key: password
```

## Testing the Configuration

After setting up the environment variables:

1. **Restart your development server**:
   ```bash
   npm run dev
   # or
   yarn dev
   ```

2. **Check the browser console** for any authentication errors

3. **Test the API connection** by trying to create or fetch apps in the workspace

## Troubleshooting

### Common Issues:

1. **"Network error"**: Check if your Flowable server is running and accessible
2. **"401 Unauthorized"**: Verify your username and password are correct
3. **"CORS error"**: Ensure your Flowable server allows requests from your frontend domain

### Debug Steps:

1. Check if environment variables are loaded:
   ```javascript
   console.log('Flowable URL:', process.env.NEXT_PUBLIC_FLOWABLE_API_BASE_URL);
   console.log('Username:', process.env.NEXT_PUBLIC_FLOWABLE_USERNAME);
   ```

2. Test API connectivity:
   ```bash
   curl -u admin:admin http://localhost:8090/app-api/app-repository/app-definitions
   ```

3. Check Flowable server logs for authentication attempts

## Example Configurations

### Local Development
```bash
NEXT_PUBLIC_FLOWABLE_API_BASE_URL=http://localhost:8090
NEXT_PUBLIC_FLOWABLE_USERNAME=admin
NEXT_PUBLIC_FLOWABLE_PASSWORD=admin
```

### Staging Environment
```bash
NEXT_PUBLIC_FLOWABLE_API_BASE_URL=https://flowable-staging.company.com
NEXT_PUBLIC_FLOWABLE_USERNAME=staging_user
NEXT_PUBLIC_FLOWABLE_PASSWORD=staging_password
```

### Production Environment
```bash
NEXT_PUBLIC_FLOWABLE_API_BASE_URL=https://flowable.company.com
NEXT_PUBLIC_FLOWABLE_USERNAME=prod_user
NEXT_PUBLIC_FLOWABLE_PASSWORD=secure_prod_password
```
