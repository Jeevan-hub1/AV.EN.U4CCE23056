/**
 * API client for the notification platform backend.
 * All calls go through localhost:8080 (the Go backend).
 */

import { log } from './logger'

const BASE_URL = 'http://localhost:8080/api/v1'

export interface Notification {
  id: string
  studentId: string
  title: string
  message: string
  notificationType: 'Placement' | 'Result' | 'Event'
  isRead: boolean
  createdAt: string
}

export interface PrioritisedNotification extends Notification {
  priorityScore: number
}

export interface PaginatedResponse {
  success: boolean
  data: {
    notifications: Notification[]
    pagination: {
      page: number
      limit: number
    }
  }
}

export interface PriorityResponse {
  success: boolean
  data: {
    topN: number
    notifications: PrioritisedNotification[]
  }
}

export type NotificationType = 'Placement' | 'Result' | 'Event' | ''

/**
 * Fetch a paginated list of notifications.
 */
export async function fetchNotifications(
  page: number,
  limit: number,
  notificationType: NotificationType = ''
): Promise<PaginatedResponse> {
  const params = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  })
  if (notificationType) params.set('notification_type', notificationType)

  const url = `${BASE_URL}/notifications?${params.toString()}`

  await log('info', 'api', `Fetching notifications: page=${page} limit=${limit} type=${notificationType || 'all'}`)

  const res = await fetch(url)

  if (!res.ok) {
    const msg = `Failed to fetch notifications: HTTP ${res.status}`
    await log('error', 'api', msg)
    throw new Error(msg)
  }

  const data: PaginatedResponse = await res.json()
  await log('info', 'api', `Fetched ${data.data?.notifications?.length ?? 0} notifications`)
  return data
}

/**
 * Fetch top-n priority notifications.
 */
export async function fetchPriorityNotifications(
  n: number,
  notificationType: NotificationType = ''
): Promise<PriorityResponse> {
  const params = new URLSearchParams({ n: String(n) })
  if (notificationType) params.set('notification_type', notificationType)

  const url = `${BASE_URL}/notifications/priority?${params.toString()}`

  await log('info', 'api', `Fetching priority notifications: n=${n} type=${notificationType || 'all'}`)

  const res = await fetch(url)

  if (!res.ok) {
    const msg = `Failed to fetch priority notifications: HTTP ${res.status}`
    await log('error', 'api', msg)
    throw new Error(msg)
  }

  const data: PriorityResponse = await res.json()
  await log('info', 'api', `Fetched ${data.data?.notifications?.length ?? 0} priority notifications`)
  return data
}
