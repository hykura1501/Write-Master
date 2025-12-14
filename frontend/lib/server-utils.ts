import { cookies } from 'next/headers'

// Get cookie value (works in server components/actions only)
export async function getCookie(name: string): Promise<string | undefined> {
  const cookieStore = await cookies()
  return cookieStore.get(name)?.value
}
