'use server'
import { cookies } from 'next/headers'

// Get cookie value (works in server components/actions only)
export async function getCookie(name: string): Promise<string | undefined> {
  const cookieStore = await cookies()
  return cookieStore.get(name)?.value
}

// Set cookie value (works in server components/actions only)
export async function setCookie(
  name: string,
  value: string,
  options?: {
    expires?: Date
    maxAge?: number
    httpOnly?: boolean
    secure?: boolean
    sameSite?: 'strict' | 'lax' | 'none'
    path?: string
  }
): Promise<void> {
  const cookieStore = await cookies()
  cookieStore.set(name, value, {
    expires: options?.expires,
    maxAge: options?.maxAge,
    httpOnly: options?.httpOnly ?? true,
    secure: options?.secure ?? process.env.NODE_ENV === 'production',
    sameSite: options?.sameSite || 'lax',
    path: options?.path || '/',
  })
}

// Delete cookie
export async function deleteCookie(name: string): Promise<void> {
  const cookieStore = await cookies()
  cookieStore.delete(name)
}
