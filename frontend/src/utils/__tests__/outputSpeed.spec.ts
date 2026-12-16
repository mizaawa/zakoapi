import { describe, expect, it } from 'vitest'
import {
  getEndToEndOutputSpeed,
  getOutputSpeedUnavailableReason,
  getSteadyOutputSpeed,
  getSteadyOutputSpeedUnavailableReason,
} from '../outputSpeed'

describe('end-to-end output delivery speed', () => {
  it('uses the full recorded duration, including the first-token wait', () => {
    const usage = { output_tokens: 1218, duration_ms: 25690, first_token_ms: 10620 }
    expect(getEndToEndOutputSpeed(usage)).toBeCloseTo(47.4114, 4)
  })

  it('supports synchronous and legacy records without first-token timing', () => {
    expect(getEndToEndOutputSpeed({ output_tokens: 50, duration_ms: 500 })).toBe(100)
  })

  it.each([null, undefined, 0, -1, NaN, Infinity])('does not calculate with invalid duration %s', (duration) => {
    expect(getEndToEndOutputSpeed({ output_tokens: 100, duration_ms: duration })).toBeNull()
  })

  it.each([null, undefined, 0, -1, NaN, Infinity])('does not calculate with invalid output %s', (tokens) => {
    expect(getEndToEndOutputSpeed({ output_tokens: tokens, duration_ms: 1000 })).toBeNull()
  })

  it.each([
    { image_count: 1 },
    { image_output_tokens: 200 },
    { billing_mode: 'image' },
    { billing_mode: 'video' },
    { billing_mode: 'video_per_request' },
    { request_type: 'live' },
    { request_type: 'cyber' },
  ])('marks non-text usage as inapplicable: %j', (fields) => {
    const usage = { output_tokens: 100, duration_ms: 1000, ...fields }
    expect(getEndToEndOutputSpeed(usage)).toBeNull()
    expect(getOutputSpeedUnavailableReason(usage)).toBe('usage.performanceNotApplicable')
  })

  it('distinguishes missing timing from no output', () => {
    expect(getOutputSpeedUnavailableReason({ output_tokens: 100 })).toBe('usage.performanceNotRecorded')
    expect(getOutputSpeedUnavailableReason({ output_tokens: 0, duration_ms: 1000 })).toBe('usage.performanceNoOutput')
  })
})

describe('output speed after the first token', () => {
  it.each(['stream', 'ws_v2', 'sync', undefined])('uses recorded timing, not the transport (%s)', (request_type) => {
    const usage = { request_type, output_tokens: 21, duration_ms: 1250, first_token_ms: 250 }
    expect(getEndToEndOutputSpeed(usage)).toBeCloseTo(16.8)
    expect(getSteadyOutputSpeed(usage)).toBe(20)
    expect(getSteadyOutputSpeed({ ...usage, first_token_ms: null })).toBeNull()
  })

  it('excludes the first token and the first-token wait from the rate', () => {
    const usage = { output_tokens: 1218, duration_ms: 25690, first_token_ms: 10620 }
    expect(getSteadyOutputSpeed(usage)).toBeCloseTo(80.7565, 3)
  })

  it('counts the whole window when the first token is immediate', () => {
    expect(getSteadyOutputSpeed({ output_tokens: 100, duration_ms: 1000, first_token_ms: 0 })).toBe(99)
  })

  it('measures a single remaining token correctly', () => {
    expect(getSteadyOutputSpeed({ output_tokens: 2, duration_ms: 2000, first_token_ms: 1000 })).toBe(1)
  })

  it('supports synchronous and legacy records without first-token timing', () => {
    expect(getSteadyOutputSpeed({ output_tokens: 50, duration_ms: 500 })).toBeNull()
  })

  it.each([null, undefined, -1, NaN, Infinity])('does not calculate with invalid first-token timing %s', (firstToken) => {
    expect(getSteadyOutputSpeed({ output_tokens: 100, duration_ms: 1000, first_token_ms: firstToken })).toBeNull()
  })

  it.each([1000, 1500])('does not calculate when first-token timing leaves no window (%s)', (firstToken) => {
    expect(getSteadyOutputSpeed({ output_tokens: 100, duration_ms: 1000, first_token_ms: firstToken })).toBeNull()
  })

  it.each([null, undefined, 0, -1, NaN, Infinity])('does not calculate with invalid duration %s', (duration) => {
    expect(getSteadyOutputSpeed({ output_tokens: 100, duration_ms: duration, first_token_ms: 100 })).toBeNull()
  })

  it.each([null, undefined, 0, -1, NaN, Infinity, 1])('does not calculate without tokens after the first %s', (tokens) => {
    expect(getSteadyOutputSpeed({ output_tokens: tokens, duration_ms: 1000, first_token_ms: 100 })).toBeNull()
  })

  it.each([
    { image_count: 1 },
    { image_output_tokens: 200 },
    { billing_mode: 'image' },
    { billing_mode: 'video' },
    { billing_mode: 'video_per_request' },
    { request_type: 'live' },
    { request_type: 'cyber' },
  ])('marks non-text usage as inapplicable: %j', (fields) => {
    const usage = { output_tokens: 100, duration_ms: 1000, first_token_ms: 100, ...fields }
    expect(getSteadyOutputSpeed(usage)).toBeNull()
    expect(getSteadyOutputSpeedUnavailableReason(usage)).toBe('usage.performanceNotApplicable')
  })

  it('explains why the post-first-token rate is unavailable', () => {
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 100 })).toBe('usage.performanceNotRecorded')
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 100, duration_ms: 1000 })).toBe('usage.performanceNotRecorded')
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 0, duration_ms: 1000, first_token_ms: 100 })).toBe('usage.performanceNoOutput')
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 1, duration_ms: 1000, first_token_ms: 100 })).toBe('usage.performanceInsufficient')
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 100, duration_ms: 1000, first_token_ms: 1000 })).toBe('usage.performanceInsufficient')
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 100, duration_ms: 1000, first_token_ms: 1500 })).toBe('usage.performanceInsufficient')
    expect(getSteadyOutputSpeedUnavailableReason({ output_tokens: 100, duration_ms: 1000, first_token_ms: 100 })).toBeNull()
  })
})
