# API Client Usage Examples

This document demonstrates how to use the refactored API system with multiple endpoints.

## Basic Usage

### Using Pre-configured Clients

```typescript
import { flowableAppApiClient, flowableFormApiClient, dmnApiClient } from '@/lib/api';

// Flowable App API
const appDefinitions = await flowableAppApiClient.get('/app-repository/app-definitions');

// Form API
const forms = await flowableFormApiClient.get('/form-definitions');

// DMN API  
const decisions = await dmnApiClient.get('/decision-definitions');
```

### Creating Custom Clients

```typescript
import { createApiClient, API_ENDPOINTS } from '@/lib/api';

// Create a client with custom auth
const customClient = createApiClient('flowableService', {
  type: 'basic',
  username: 'custom-user',
  password: 'custom-pass'
});

// Use the client
const data = await customClient.get('/runtime/process-instances');
```

## Advanced Usage

### Different HTTP Methods

```typescript
import { flowableProcessApiClient } from '@/lib/api';

// GET with query parameters
const processes = await flowableProcessApiClient.get('/runtime/process-instances', {
  size: 20,
  start: 0,
  sort: 'startTime',
  order: 'desc'
});

// POST to start a process
const processInstance = await flowableProcessApiClient.post('/runtime/process-instances', {
  processDefinitionKey: 'myProcess',
  variables: [
    { name: 'var1', value: 'value1' }
  ]
});

// PUT to update
const updated = await flowableProcessApiClient.put('/runtime/executions/123', {
  action: 'signal'
});

// DELETE
await flowableProcessApiClient.delete('/runtime/process-instances/123');
```

### Text/Binary Content

```typescript
import { flowableContentApiClient } from '@/lib/api';

// Get text content
const xmlContent = await flowableContentApiClient.getText('/content-items/123/data');

// Post text content
const result = await flowableContentApiClient.postText('/content-items', xmlData);
```

## Hook Migration Examples

### Before (Old Pattern)
```typescript
const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions`, {
  method: 'GET',
  headers: getFlowableAuthHeaders(),
});
```

### After (New Pattern)
```typescript
const appDefinitions = await flowableAppApiClient.get('/app-repository/app-definitions');
```

## Available Endpoints

- `appApiClient` - Main application API
- `flowableAppApiClient` - Flowable App API
- `flowableServiceApiClient` - Flowable Service API
- `flowableFormApiClient` - Flowable Form API
- `flowableDmnApiClient` - Flowable DMN API
- `flowableProcessApiClient` - Flowable Process API
- `flowableTaskApiClient` - Flowable Task API
- `flowableContentApiClient` - Flowable Content API
- `formApiClient` - Custom Form API
- `dmnApiClient` - Custom DMN API

## Adding New Endpoints

1. Add to `API_ENDPOINTS` in `src/lib/api.ts`:
```typescript
export const API_ENDPOINTS = {
  // existing endpoints...
  myNewApi: `${API_BASE_URL}/my-new-api`,
} as const;
```

2. Create a pre-configured client:
```typescript
export const myNewApiClient = new ApiClient('myNewApi');
```

3. Use it in your code:
```typescript
import { myNewApiClient } from '@/lib/api';
const data = await myNewApiClient.get('/some-endpoint');
```