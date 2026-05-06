/**
 * Page 1 — All Notifications
 * Displays paginated notifications with read/unread visual distinction.
 * Supports filtering by notification type.
 */
import React, { useState, useEffect, useCallback } from 'react'
import {
  Container,
  Box,
  Typography,
  CircularProgress,
  Pagination,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  ToggleButton,
  ToggleButtonGroup,
  Chip,
  Divider,
  Skeleton,
  Stack,
} from '@mui/material'
import NotificationsIcon from '@mui/icons-material/Notifications'
import { fetchNotifications, Notification, NotificationType } from '@/lib/api'
import { log } from '@/lib/logger'
import NotificationCard from '@/components/NotificationCard'
import ErrorAlert from '@/components/ErrorAlert'
import EmptyState from '@/components/EmptyState'

const LIMIT_OPTIONS = [5, 10, 20, 50]

export default function AllNotificationsPage() {
  const [notifications, setNotifications] = useState<Notification[]>([])
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(10)
  const [typeFilter, setTypeFilter] = useState<NotificationType>('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [hasMore, setHasMore] = useState(true)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      await log('info', 'page', `Loading all notifications: page=${page} limit=${limit} type=${typeFilter || 'all'}`)
      const res = await fetchNotifications(page, limit, typeFilter)
      const items = res.data?.notifications ?? []
      setNotifications(items)
      setHasMore(items.length === limit)
      await log('info', 'page', `Loaded ${items.length} notifications`)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to load notifications'
      setError(msg)
      await log('error', 'page', `Failed to load notifications: ${msg}`)
    } finally {
      setLoading(false)
    }
  }, [page, limit, typeFilter])

  useEffect(() => {
    log('info', 'page', 'All Notifications page mounted')
    load()
  }, [load])

  // Reset to page 1 when filter or limit changes
  const handleTypeChange = (_: React.MouseEvent<HTMLElement>, val: NotificationType) => {
    setTypeFilter(val ?? '')
    setPage(1)
  }

  const handleLimitChange = (val: number) => {
    setLimit(val)
    setPage(1)
  }

  const unreadCount = notifications.filter((n) => !n.isRead).length
  const readCount = notifications.filter((n) => n.isRead).length

  return (
    <Container maxWidth="md" sx={{ py: { xs: 3, sm: 4 } }}>
      {/* Page header */}
      <Box display="flex" alignItems="center" gap={1.5} mb={1}>
        <NotificationsIcon sx={{ color: 'primary.main', fontSize: 32 }} />
        <Typography variant="h5" fontWeight={700}>
          All Notifications
        </Typography>
      </Box>
      <Typography variant="body2" color="text.secondary" mb={3}>
        Stay updated with the latest placements, results, and campus events.
      </Typography>

      {/* Filters row */}
      <Box
        display="flex"
        flexWrap="wrap"
        alignItems="center"
        justifyContent="space-between"
        gap={2}
        mb={2}
      >
        {/* Type filter */}
        <ToggleButtonGroup
          value={typeFilter}
          exclusive
          onChange={handleTypeChange}
          size="small"
          sx={{ flexWrap: 'wrap' }}
        >
          <ToggleButton value="">All</ToggleButton>
          <ToggleButton value="Placement" sx={{ color: '#16a34a' }}>Placement</ToggleButton>
          <ToggleButton value="Result" sx={{ color: '#d97706' }}>Result</ToggleButton>
          <ToggleButton value="Event" sx={{ color: '#2563eb' }}>Event</ToggleButton>
        </ToggleButtonGroup>

        {/* Per-page selector */}
        <FormControl size="small" sx={{ minWidth: 110 }}>
          <InputLabel>Per page</InputLabel>
          <Select
            value={limit}
            label="Per page"
            onChange={(e) => handleLimitChange(Number(e.target.value))}
          >
            {LIMIT_OPTIONS.map((o) => (
              <MenuItem key={o} value={o}>{o}</MenuItem>
            ))}
          </Select>
        </FormControl>
      </Box>

      {/* Stats row */}
      {!loading && notifications.length > 0 && (
        <Box display="flex" gap={1} mb={2} flexWrap="wrap">
          <Chip label={`${unreadCount} unread`} color="primary" size="small" variant="filled" />
          <Chip label={`${readCount} read`} size="small" variant="outlined" />
        </Box>
      )}

      <Divider sx={{ mb: 2 }} />

      {/* Error */}
      {error && <ErrorAlert message={error} onRetry={load} />}

      {/* Loading skeletons */}
      {loading && (
        <Stack spacing={1.5}>
          {Array.from({ length: limit > 5 ? 5 : limit }).map((_, i) => (
            <Skeleton key={i} variant="rounded" height={100} />
          ))}
        </Stack>
      )}

      {/* Notification list */}
      {!loading && !error && notifications.length === 0 && (
        <EmptyState message="No notifications found for the selected filter." />
      )}

      {!loading && !error && notifications.map((n) => (
        <NotificationCard key={n.id} notification={n} />
      ))}

      {/* Pagination */}
      {!loading && !error && (notifications.length > 0 || page > 1) && (
        <Box display="flex" justifyContent="center" mt={4}>
          <Pagination
            page={page}
            count={hasMore ? page + 1 : page}
            onChange={(_, val) => setPage(val)}
            color="primary"
            shape="rounded"
            showFirstButton
            showLastButton={false}
            siblingCount={1}
          />
        </Box>
      )}

      {loading && (
        <Box display="flex" justifyContent="center" mt={4}>
          <CircularProgress size={28} />
        </Box>
      )}
    </Container>
  )
}
