import { createBrowserRouter } from 'react-router';
import { HealthStatus } from './features/health/HealthStatus.tsx';

export const router = createBrowserRouter([
  {
    path: '/',
    element: (
      <main>
        <h1>Ultra Learning App</h1>
        <HealthStatus />
      </main>
    ),
  },
]);
