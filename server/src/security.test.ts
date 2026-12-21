import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { hashPassword, hashToken, parseCookies, sessionCookie, verifyPassword } from './security'

describe('authentication security primitives', () => {
  it('stores a salted scrypt digest rather than the password', async () => { const first = await hashPassword('correct horse battery'); const second = await hashPassword('correct horse battery'); assert.notEqual(first, 'correct horse battery'); assert.notEqual(first, second); assert.equal(await verifyPassword('correct horse battery', first), true); assert.equal(await verifyPassword('wrong password', first), false) })
  it('rejects passwords that are too short', async () => { await assert.rejects(() => hashPassword('short'), /PASSWORD_TOO_SHORT/) })
  it('uses a one-way hash for session token storage', () => assert.notEqual(hashToken('opaque-token'), 'opaque-token'))
  it('creates an HttpOnly session cookie and parses it', () => { const cookie = sessionCookie('token with spaces', 120); assert.match(cookie, /HttpOnly/); assert.equal(parseCookies(cookie).examprep_session, 'token with spaces') })
})
