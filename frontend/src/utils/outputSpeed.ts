import { isVideoMode } from '@/constants/channel'

interface OutputSpeedUsage {
  output_tokens?: number | null
  duration_ms?: number | null
  first_token_ms?: number | null
  image_count?: number | null
  image_output_tokens?: number | null
  billing_mode?: string | null
  request_type?: string | null
}

const isNonTextUsage = (usage: OutputSpeedUsage): boolean =>
  (usage.image_count ?? 0) > 0 ||
  (usage.image_output_tokens ?? 0) > 0 ||
  usage.billing_mode === 'image' ||
  isVideoMode(usage.billing_mode) ||
  usage.request_type === 'live' ||
  usage.request_type === 'cyber'

export function getEndToEndOutputSpeed(usage: OutputSpeedUsage): number | null {
  if (isNonTextUsage(usage)) return null
  const tokens = usage.output_tokens
  const duration = usage.duration_ms
  if (tokens == null || !Number.isFinite(tokens) || tokens <= 0) return null
  if (duration == null || !Number.isFinite(duration) || duration <= 0) return null

  // Include first-token latency in the recorded total forwarding duration.
  const speed = tokens / (duration / 1000)
  return Number.isFinite(speed) ? speed : null
}

/**
 * Output speed after the first token: only the tokens emitted after the first
 * one, divided by the time left once that first token had arrived. Requires a
 * recorded first-token latency measured from the same start as duration_ms.
 */
export function getSteadyOutputSpeed(usage: OutputSpeedUsage): number | null {
  const remainingTokens = getTokensAfterFirst(usage)
  const remainingMs = getRemainingGenerationMs(usage)
  if (remainingTokens == null || remainingMs == null) return null

  const speed = remainingTokens / (remainingMs / 1000)
  return Number.isFinite(speed) ? speed : null
}

const getTokensAfterFirst = (usage: OutputSpeedUsage): number | null => {
  if (isNonTextUsage(usage)) return null
  const tokens = usage.output_tokens
  if (tokens == null || !Number.isFinite(tokens) || tokens < 2) return null
  return tokens - 1
}

const getRemainingGenerationMs = (usage: OutputSpeedUsage): number | null => {
  const duration = usage.duration_ms
  const firstToken = usage.first_token_ms
  if (duration == null || !Number.isFinite(duration) || duration <= 0) return null
  if (firstToken == null || !Number.isFinite(firstToken) || firstToken < 0) return null
  const remaining = duration - firstToken
  return remaining > 0 ? remaining : null
}

export function getOutputSpeedUnavailableReason(usage: OutputSpeedUsage): string {
  if (isNonTextUsage(usage)) return 'usage.performanceNotApplicable'
  if (usage.output_tokens === 0) return 'usage.performanceNoOutput'
  return 'usage.performanceNotRecorded'
}

export function getSteadyOutputSpeedUnavailableReason(usage: OutputSpeedUsage): string | null {
  if (isNonTextUsage(usage)) return 'usage.performanceNotApplicable'
  const tokens = usage.output_tokens
  if (tokens != null && Number.isFinite(tokens) && tokens <= 0) return 'usage.performanceNoOutput'
  if (getRemainingGenerationMs(usage) == null) {
    const firstToken = usage.first_token_ms
    const duration = usage.duration_ms
    if (
      firstToken != null && Number.isFinite(firstToken) &&
      duration != null && Number.isFinite(duration) && duration > 0 &&
      firstToken >= duration
    ) {
      return 'usage.performanceInsufficient'
    }
    return 'usage.performanceNotRecorded'
  }
  if (getTokensAfterFirst(usage) == null) return 'usage.performanceInsufficient'
  return null
}
