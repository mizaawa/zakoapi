import { describe, expect, it } from 'vitest'
import { adminApiKeyLabel } from '../maskApiKey'

describe('admin API key labels', () => {
  it('shows the server mask once, even when an older server sends a full key', () => {
    expect(adminApiKeyLabel('****1234', 42)).toBe('****1234')
    expect(adminApiKeyLabel('legacy-key-1234', 42)).toBe('****1234')
  })

  it('identifies keys without a safe suffix by ID', () => {
    expect(adminApiKeyLabel('', 42)).toBe('#42')
    expect(adminApiKeyLabel('short', 42)).toBe('#42')
  })
})
