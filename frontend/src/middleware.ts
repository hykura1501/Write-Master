import { NextRequest, NextResponse } from 'next/server'
import { PATH, PRIVATE_PATH, PUBLIC_PATH } from './lib/constants/path'
import { getCookie, setCookie, deleteCookie } from './lib/utils/server-utils'
import { apiClient } from './lib/api'

export async function middleware(request: NextRequest) {
  const pathname = request.nextUrl.pathname

  // Allow public paths
  if (PUBLIC_PATH.some((path) => pathname.startsWith(path))) {
    return NextResponse.next()
  }

  const isPrivatePath =
    pathname === PATH.HOME ||
    PRIVATE_PATH.some((path) => pathname.startsWith(path))
  
  const accessToken = await getCookie('accessToken')

  // If accessing private path without access token, try to refresh
  if (isPrivatePath && !accessToken) {
    const refreshToken = await getCookie('refreshToken')
    
    if (!refreshToken) {
      // No refresh token, redirect to login
      return NextResponse.redirect(new URL(PATH.LOGIN, request.url))
    }

    try {
      // Try to refresh access token
      const authResponse = await apiClient.post<{
        access_token: string
        refresh_token: string
        access_token_expires_at: string
        refresh_token_expires_at: string
      }>('/api/auth/refresh', {
        refresh_token: refreshToken,
      })
      
      if (authResponse.access_token && authResponse.refresh_token) {
        // Save new tokens
        await setCookie('accessToken', authResponse.access_token, {
          expires: new Date(authResponse.access_token_expires_at),
          httpOnly: true,
        })
        await setCookie('refreshToken', authResponse.refresh_token, {
          expires: new Date(authResponse.refresh_token_expires_at),
          httpOnly: true,
        })
        
        // Redirect back to original path
        return NextResponse.redirect(new URL(pathname, request.url))
      }
    } catch {
      // Refresh failed, clear tokens and redirect to login
      await deleteCookie('accessToken')
      await deleteCookie('refreshToken')
      return NextResponse.redirect(new URL(PATH.LOGIN, request.url))
    }

    // If refresh failed, redirect to login
    return NextResponse.redirect(new URL(PATH.LOGIN, request.url))
  }

  return NextResponse.next()
}

export const config = {
  matcher: [
    '/((?!_next/static|_next/image|favicon\\.ico|\\.well-known/appspecific/com\\.chrome\\.devtools|assets/images).*)'
  ]
}

