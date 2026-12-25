import type { Container, ContainerAction } from "../types/container";
import { getToken } from "./auth";

export class SessionExpiredError extends Error {}

async function fetchWithToken(path: string, method: string): Promise<Response> {
  const response = await fetch(path, {
    method,
    headers: { Authorization: `Bearer ${getToken()}` },
  })
  if (response.status === 401) {
    throw new SessionExpiredError()
  }

  return response
}

export async function fetchContainers(): Promise<Container[]> {
    const response = await fetchWithToken('/api/containers', 'GET');
    if(!response.ok) {
        throw new Error("Container konnten nicht geladen werden");
    }

    return response.json();
}

export async function runContainerAction(
  containerId: string,
  containerAction: ContainerAction,
): Promise<void> {
  const response = await fetchWithToken(`/api/containers/${containerId}/${containerAction}`, 'POST')
  if (!response.ok) {
    throw new Error('Aktion fehlgeschlagen')
  }
}