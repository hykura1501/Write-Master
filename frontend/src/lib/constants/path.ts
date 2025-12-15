export const PATH = {
  HOME: '/',
  LOGIN: '/login',
  REGISTER: '/register',
  WRITING: '/writing',
  IELTS: '/ielts',
  SENTENCE: '/sentence',
} as const

export const PUBLIC_PATH = [
  '/login',
  '/register',
  '/api/auth',
]

export const PRIVATE_PATH = [
  '/writing',
  '/ielts',
  '/sentence',
]

