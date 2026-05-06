/**
 * Page 2 — Priority Inbox
 * Displays top-n priority notifications scored by type weight and recency.
 * Supports type filtering and configurable n.
 */
import React, { useState, useEffect, useCallback } from 'react'
import {
  Container,
  Box,
  Typography,
  CircularProgress,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  ToggleButton,
  ToggleButtonGroup,
  Chip,
  Divider,
  Alert,
  Skeleton,
  Stack,
  Tooltip,
  Paper,
} from '@mui/material'
import StarIcon from '@mui/icons-material/Star'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import { fetchPriorityNotifications, PrioritisedNotification, NotificationType } from '@/lib/api'
import { log } from '@/lib/logger'
import NotificationCard from '@/components/NotificationCard'
import ErrorAlert from '@/components/ErrorAlert'
import EmptyState from '@/components/EmptyState'

const N_OPTIONS = [5, 10, 15, 20, 25, 50]

export default function PriorityInboxPage() {
  const [notifications, setNotifications] = useState<PrioritisedNotification[]>([])
  const [n, setN] = useState(10)
  const [typeFilter, setTypeFilter] = useState<NotificationType>('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      await log('info', 'page', `Loading priority inbox: n=${n} type=${typeFilter || 'all'}`)
      const res = await fetchPriorityNotifications(n, typeFilter)
      const items = res.data?.notifications ?? []
      setNotifications(items)
      await log('info', 'page', `Loaded ${items.length} priority notifications`)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to load priority notifications'
      setError(msg)
      await log('error', 'page', `Failed to load priority notifications: ${msg}`)
    } finally {
      setLoading(false)
    }
  }, [n, typeFilter])

  useEffect(() => {
    log('info', 'page', 'Priority Inbox page mounted')
    load()
  }, [load])

  const handleTypeChange = (_: React.MouseEvent<HTMLElement>, val: NotificationType) => {
    setTypeFilter(val ?? '')
  }

  const topScore = notifications[0]?.priorityScore ?? null
  const placementCount = notifications.filter((n) => n.notificationType === 'Placement').length
  const resultCount = notifications.filter((n) => n.notificationType === 'Result').length
  const eventCount = notifications.filter((n) => n.notificationType === 'Event').length

  return (
    <Container maxWidth="md" sx={{ py: { xs: 3, sm: 4 } }}>
      {/* Page header */}
      <Box display="flex" alignItems="center" gap={1.5} mb={1}>
        <StarIcon sx={{ color: '#7c3aed', fontSize: 32 }} />
        <Typography variant="h5" fontWeight={700}>
          Priority Inbox
        </Typography>
      </Box>
      <Typography variant="body2" color="text.secondary" mb={3}>
        Your most important unread notifications, ranked by type and recency.
      </Typography>

      {/* Scoring info banner */}
      <Alert
        icon={<InfoOutlinedIcon fontSize="small" />}
        severity="info"
        sx={{ mb: 3, borderRadius: 2, fontSize: '0.82rem' }}
      >
        <strong>Priority Score</strong> = Type Weight × Recency &nbsp;|&nbsp;
        Placement = 100 &nbsp;·&nbsp; Result = 60 &nbsp;·&nbsp; Event = 20 &nbsp;|&nbsp;
        Recency = 1 / (1 + hours elapsed)
      </Alert>

      {/* Controls row */}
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

        {/* Top-n selector */}
        <FormControl size="small" sx={{ minWidth: 110 }}>
          <InputLabel>Show top</InputLabel>
          <Select
            value={n}
            label="Show top"
            onChange={(e) => setN(Number(e.target.value))}
          >
            {N_OPTIONS.map((o) => (
              <MenuItem key={o} value={o}>Top {o}</MenuItem>
            ))}
          </Select>
        </FormControl>
      </Box>

      {/* Stats row */}
      {!loading && notifications.length > 0 && (
        <Box display="flex" gap={1} mb={2} flexWrap="wrap" alignItems="center">
          <Chip
            label={`${notifications.length} notifications`}
            size="small"
            sx={{ backgroundColor: '#7c3aed', color: '#fff', fontWeight: 700 }}
          />
          {placementCount > 0 && (
            <Chip label={`${placementCount} Placement`} color="success" size="small" />
          )}
          {resultCount > 0 && (
            <Chip label={`${resultCount} Result`} color="warning" size="small" />
          )}
          {eventCount > 0 && (
            <Chip label={`${eventCount} Event`} color="info" size="small" />
          )}
          {topScore !== null && (
            <Tooltip title="Highest priority score in this list" arrow>
              <Chip
                label={`Top score: ${topScore}`}
                size="small"
                sx={{ backgroundColor: '#f3e8ff', color: '#7c3aed', fontWeight: 700 }}
              />
            </Tooltip>
          )}
        </Box>
      )}

      <Divider sx={{ mb: 2 }} />

      {/* Error */}
      {error && <ErrorAlert message={error} onRetry={load} />}

      {/* Loading skeletons */}
      {loading && (
        <Stack spacing={1.5}>
          {Array.from({ length: n > 5 ? 5 : n }).map((_, i) => (
            <Skeleton key={i} variant="rounded" height={100} />
          ))}
        </Stack>
      )}

      {/* Empty state */}
      {!loading && !error && notifications.length === 0 && (
        <EmptyState message="No unread notifications found. You're all caught up!" />
      )}

      {/* Priority notification list */}
      {!loading && !error && notifications.map((n, idx) => (
        <Box key={n.id} position="relative">
          {/* Rank badge */}
          <Paper
            elevation={0}
            sx={{
              position: 'absolute',
              left: -36,
              top: 16,
              width: 24,
              height: 24,
              borderRadius: '50%',
              backgroundColor: idx === 0 ? '#7c3aed' : idx === 1 ? '#9d4edd' : '#c084fc',
              display: { xs: 'none', sm: 'flex' },
              alignItems: 'center',
              justifyContent: 'center',
              zIndex: 1,
            }}
          >
            <Typography variant="caption" sx={{ color: '#fff', fontWeight: 700, fontSize: '0.65rem' }}>
              {idx + 1}
            </Typography>
          </Paper>
          <NotificationCard notification={n} showScore />
        </Box>
      ))}

      {loading && (
        <Box display="flex" justifyContent="center" mt={4}>
          <CircularProgress size={28} sx={{ color: '#7c3aed' }} />
        </Box>
      )}
    </Container>
  )
}
