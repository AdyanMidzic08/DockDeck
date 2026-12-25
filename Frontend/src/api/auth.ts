const tokenStorageKey = 'dockdeck-token'

export function getToken(): string | null {
  return localStorage.getItem(tokenStorageKey)
}

export function logout(): void {
  localStorage.removeItem(tokenStorageKey)
}

export async function login(username: string, password: string): Promise<void> {
  const response = await fetch('/api/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  if (response.status === 401) {
    throw new Error('Benutzername oder Passwort ist falsch')
  }
  if (!response.ok) {
    throw new Error('Anmeldung fehlgeschlagen')
  }

  const loginResponse: { token: string } = await response.json()
  localStorage.setItem(tokenStorageKey, loginResponse.token)
}
