/**
 * Logging middleware for the frontend.
 * Posts structured log entries to the evaluation logging service.
 *
 * Usage:
 *   import { log } from '@/lib/logger'
 *   log('info', 'page', 'Notifications page loaded')
 */

const LOG_ENDPOINT = 'http://20.207.122.201/evaluation-service/logs'

type Level = 'debug' | 'info' | 'warn' | 'error' | 'fatal'
type FrontendPackage =
  | 'api'
  | 'component'
  | 'hook'
  | 'page'
  | 'state'
  | 'style'
  | 'auth'
  | 'config'
  | 'middleware'
  | 'utils'

interface LogPayload {
  stack: 'frontend'
  level: Level
  package: FrontendPackage
  message: string
}

/**
 * log sends a structured log entry to the evaluation logging service.
 * Fire-and-forget — does not throw on failure.
 */
export async function log(
  level: Level,
  pkg: FrontendPackage,
  message: string
): Promise<void> {
  const payload: LogPayload = {
    stack: 'frontend',
    level,
    package: pkg,
    message,
  }

  try {
    await fetch(LOG_ENDPOINT, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
  } catch {
    // Silently fail — logging must never break the UI
    console.error('[logger] Failed to post log:', payload)
  }
}
