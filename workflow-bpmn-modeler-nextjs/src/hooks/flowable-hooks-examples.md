# Flowable API Hooks Usage Examples

This document provides examples of how to use the Flowable API hooks in your React components.

## Setup

Make sure you have the following environment variables configured:

```env
NEXT_PUBLIC_FLOWABLE_API_BASE_URL=http://localhost:8090
NEXT_PUBLIC_FLOWABLE_USERNAME=your_username
NEXT_PUBLIC_FLOWABLE_PASSWORD=your_password
```

## App Definitions Hook

```tsx
import { useFlowableAppDefinitions } from '@/hooks';

function AppDefinitionsComponent() {
  const {
    appDefinitions,
    loading,
    error,
    total,
    fetchAppDefinitions,
    getAppDefinition,
    executeAppDefinitionAction,
    getAppModel,
    getAppDefinitionContent
  } = useFlowableAppDefinitions();

  // Fetch app definitions with filters
  const handleFetchApps = async () => {
    await fetchAppDefinitions({
      category: 'my-category',
      latest: true,
      sort: 'name'
    });
  };

  // Get a specific app definition
  const handleGetApp = async (appId: string) => {
    const app = await getAppDefinition(appId);
    console.log('App definition:', app);
  };

  // Update app category
  const handleUpdateCategory = async (appId: string) => {
    const result = await executeAppDefinitionAction(appId, {
      category: 'new-category'
    });
    console.log('Updated app:', result);
  };

  // Get app model
  const handleGetModel = async (appId: string) => {
    const model = await getAppModel(appId);
    console.log('App model:', model);
  };

  return (
    <div>
      <button onClick={handleFetchApps}>Fetch Apps</button>
      {loading && <p>Loading...</p>}
      {error && <p>Error: {error.message}</p>}
      <p>Total: {total}</p>
      <ul>
        {appDefinitions.map(app => (
          <li key={app.id}>
            {app.name} - {app.key}
            <button onClick={() => handleGetApp(app.id)}>View Details</button>
          </li>
        ))}
      </ul>
    </div>
  );
}
```

## App Deployments Hook

```tsx
import { useFlowableAppDeployments } from '@/hooks';

function AppDeploymentsComponent() {
  const {
    appDeployments,
    loading,
    error,
    total,
    fetchAppDeployments,
    getAppDeployment,
    deleteAppDeployment,
    uploadDeployment,
    listDeploymentResources
  } = useFlowableAppDeployments();

  // Fetch deployments
  const handleFetchDeployments = async () => {
    await fetchAppDeployments({
      category: 'my-apps',
      sort: 'deployTime'
    });
  };

  // Upload new deployment
  const handleFileUpload = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (file) {
      const result = await uploadDeployment(file, 'tenant-id', 'creator-id');
      console.log('Uploaded deployment:', result);
    }
  };

  // Delete deployment
  const handleDeleteDeployment = async (deploymentId: string) => {
    const success = await deleteAppDeployment(deploymentId);
    if (success) {
      console.log('Deployment deleted successfully');
    }
  };

  return (
    <div>
      <input type="file" onChange={handleFileUpload} accept=".app,.zip,.bar" />
      <button onClick={handleFetchDeployments}>Fetch Deployments</button>
      {loading && <p>Loading...</p>}
      {error && <p>Error: {error.message}</p>}
      <ul>
        {appDeployments.map(deployment => (
          <li key={deployment.id}>
            {deployment.name} - {deployment.category}
            <button onClick={() => handleDeleteDeployment(deployment.id)}>Delete</button>
          </li>
        ))}
      </ul>
    </div>
  );
}
```

## App Variables Hook

```tsx
import { useFlowableAppVariables } from '@/hooks';

function AppVariablesComponent() {
  const {
    appVariables,
    loading,
    error,
    total,
    fetchAppVariables,
    getAppVariable,
    updateAppVariable,
    createAppVariables,
    deleteAppVariable
  } = useFlowableAppVariables();

  const appDefinitionKey = 'my-app-key';

  // Fetch app variables
  const handleFetchVariables = async () => {
    await fetchAppVariables({
      appDefinitionKey,
      sort: 'name'
    });
  };

  // Get a specific variable
  const handleGetVariable = async (variableName: string) => {
    const variable = await getAppVariable(variableName, appDefinitionKey);
    console.log('Variable:', variable);
  };

  // Create new variables
  const handleCreateVariables = async () => {
    const variables = [
      { name: 'app-title', type: 'string', value: 'My App' },
      { name: 'max-users', type: 'integer', value: '100' }
    ];
    const result = await createAppVariables(appDefinitionKey, variables);
    console.log('Created variables:', result);
  };

  // Update a variable
  const handleUpdateVariable = async () => {
    const result = await updateAppVariable(
      'app-title',
      appDefinitionKey,
      { name: 'app-title', type: 'string', value: 'Updated App Title' }
    );
    console.log('Updated variable:', result);
  };

  return (
    <div>
      <button onClick={handleFetchVariables}>Fetch Variables</button>
      <button onClick={handleCreateVariables}>Create Variables</button>
      {loading && <p>Loading...</p>}
      {error && <p>Error: {error.message}</p>}
      <ul>
        {appVariables.map(variable => (
          <li key={variable.name}>
            {variable.name}: {variable.value} ({variable.type})
          </li>
        ))}
      </ul>
    </div>
  );
}
```

## Page Definitions Hook

```tsx
import { useFlowablePageDefinitions } from '@/hooks';

function PageDefinitionsComponent() {
  const {
    pageDefinitions,
    loading,
    error,
    total,
    fetchPageDefinitions,
    getPageDefinition
  } = useFlowablePageDefinitions();

  // Fetch page definitions
  const handleFetchPages = async () => {
    await fetchPageDefinitions({
      appDefinitionKey: 'my-app-key',
      sort: 'name'
    });
  };

  // Get a specific page definition
  const handleGetPage = async (pageId: string) => {
    const page = await getPageDefinition(pageId);
    console.log('Page definition:', page);
  };

  return (
    <div>
      <button onClick={handleFetchPages}>Fetch Pages</button>
      {loading && <p>Loading...</p>}
      {error && <p>Error: {error.message}</p>}
      <ul>
        {pageDefinitions.map(page => (
          <li key={page.id}>
            {page.name} - {page.key}
            <button onClick={() => handleGetPage(page.id)}>View Details</button>
          </li>
        ))}
      </ul>
    </div>
  );
}
```

## Error Handling

All hooks provide error handling through the `error` state. The error object contains:

```typescript
{
  message: string;
  status: string | number;
}
```

Common error statuses:
- `404`: Resource not found
- `400`: Bad request (invalid parameters)
- `401`: Unauthorized
- `NETWORK_ERROR`: Network connectivity issues

## TypeScript Support

All hooks are fully typed with TypeScript interfaces. Import the types you need:

```tsx
import type {
  AppDefinitionResponse,
  AppDeploymentsQuery,
  AppVariableResource,
  PageDefinitionResponse
} from '@/types/flowable';
```
