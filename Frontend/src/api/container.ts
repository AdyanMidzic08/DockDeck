import type { Container, ContainerAction } from "../types/container";

export async function fetchContainers(): Promise<Container[]> {
    const response = await fetch('/api/containers');
    if(!response.ok) {
        throw new Error("Container konnten nicht geladen werden");
    }

    return response.json();
}

export async function runContainerAction(
  containerId: string,
  containerAction: ContainerAction,
): Promise<void> {
  const response = await fetch(`/api/containers/${containerId}/${containerAction}`, {
    method: 'POST',
  })
  if (!response.ok) {
    throw new Error('Aktion fehlgeschlagen')
  }
}