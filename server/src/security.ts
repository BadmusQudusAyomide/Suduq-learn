import { createHash, randomBytes, scrypt as scryptCallback, timingSafeEqual } from 'node:crypto'
import { promisify } from 'node:util'
const scrypt = promisify(scryptCallback); const KEY_LENGTH = 64
export async function hashPassword(password: string) { if (password.length < 10) throw new Error('PASSWORD_TOO_SHORT'); const salt = randomBytes(16).toString('hex'); const derived = await scrypt(password, salt, KEY_LENGTH) as Buffer; return `scrypt$${salt}$${derived.toString('hex')}` }
export async function verifyPassword(password: string, stored: string) { const [algorithm, salt, expectedHex] = stored.split('$'); if (algorithm !== 'scrypt' || !salt || !expectedHex) return false; const actual = await scrypt(password, salt, KEY_LENGTH) as Buffer; const expected = Buffer.from(expectedHex, 'hex'); return expected.length === actual.length && timingSafeEqual(expected, actual) }
export function newOpaqueToken() { return randomBytes(32).toString('base64url') }
export function hashToken(token: string) { return createHash('sha256').update(token).digest('hex') }
export function parseCookies(header: string | undefined) { return Object.fromEntries((header ?? '').split(';').map(item => item.trim()).filter(Boolean).map(item => { const index = item.indexOf('='); return [item.slice(0, index), decodeURIComponent(item.slice(index + 1))] })) }
export function sessionCookie(token: string, maxAgeSeconds: number) { return `examprep_session=${encodeURIComponent(token)}; Max-Age=${maxAgeSeconds}; HttpOnly; SameSite=Lax; Path=/` }
export const clearSessionCookie = 'examprep_session=; Max-Age=0; HttpOnly; SameSite=Lax; Path=/'
