import { useHealth } from './useHealth.ts';

export function HealthStatus() {
  const { isPending, isError } = useHealth();

  if (isPending) return <p role="status">Connexion au service…</p>;
  if (isError) return <p role="alert">Le service ne répond pas.</p>;
  return <p role="status">Le service fonctionne.</p>;
}
