/**
 * NotificationCard — displays a single notification with visual distinction
 * between read and unread states.
 */
import React from 'react'
import {
  Card,
  CardContent,
  Typography,
  Chip,
  Box,
  Tooltip,
} from '@mui/material'
import WorkIcon from '@mui/icons-material/Work'
import SchoolIcon from '@mui/icons-material/School'
import EventIcon from '@mui/icons-material/Event'
import FiberManualRecordIcon from '@mui/icons-material/FiberManualRecord'
import { Notification, PrioritisedNotification } from '@/lib/api'

interface Props {
  notification: Notification | PrioritisedNotification
  showScore?: boolean
}

const typeConfig = {
  Placement: {
    color: 'success' as const,
    icon: <WorkIcon fontSize="small" />,
    bg: '#f0fdf4',
    border: '#86efac',
  },
  Result: {
    color: 'warning' as const,
    icon: <SchoolIcon fontSize="small" />,
    bg: '#fffbeb',
    border: '#fcd34d',
  },
  Event: {
    color: 'info' as const,
    icon: <EventIcon fontSize="small" />,
    bg: '#eff6ff',
    border: '#93c5fd',
  },
}

function formatDate(dateStr: string): string {
  const date = new Date(dateStr)
  return date.toLocaleString('en-IN', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export default function NotificationCard({ notification, showScore = false }: Props) {
  const config = typeConfig[notification.notificationType] ?? typeConfig.Event
  const isPrioritised = 'priorityScore' in notification
  const score = isPrioritised ? (notification as PrioritisedNotification).priorityScore : null

  return (
    <Card
      sx={{
        mb: 1.5,
        border: `1.5px solid`,
        borderColor: notification.isRead ? '#e5e7eb' : config.border,
        backgroundColor: notification.isRead ? '#fafafa' : config.bg,
        opacity: notification.isRead ? 0.75 : 1,
        transition: 'all 0.2s ease',
        '&:hover': {
          boxShadow: '0 4px 16px rgba(0,0,0,0.12)',
          transform: 'translateY(-1px)',
        },
      }}
    >
      <CardContent sx={{ pb: '12px !important', pt: 2, px: 2.5 }}>
        {/* Header row */}
        <Box display="flex" alignItems="flex-start" justifyContent="space-between" gap={1}>
          <Box display="flex" alignItems="center" gap={1} flexWrap="wrap" flex={1}>
            {/* Unread dot */}
            {!notification.isRead && (
              <FiberManualRecordIcon
                sx={{ fontSize: 10, color: config.border, mt: 0.3, flexShrink: 0 }}
              />
            )}

            <Typography
              variant="subtitle1"
              sx={{
                fontWeight: notification.isRead ? 500 : 700,
                color: notification.isRead ? 'text.secondary' : 'text.primary',
                lineHeight: 1.3,
              }}
            >
              {notification.title}
            </Typography>
          </Box>

          {/* Right side chips */}
          <Box display="flex" alignItems="center" gap={0.75} flexShrink={0}>
            <Chip
              icon={config.icon}
              label={notification.notificationType}
              color={config.color}
              size="small"
              variant={notification.isRead ? 'outlined' : 'filled'}
            />
            {showScore && score !== null && (
              <Tooltip title="Priority Score" arrow>
                <Chip
                  label={`⚡ ${score}`}
                  size="small"
                  sx={{
                    backgroundColor: '#7c3aed',
                    color: '#fff',
                    fontWeight: 700,
                    fontSize: '0.7rem',
                  }}
                />
              </Tooltip>
            )}
            {notification.isRead && (
              <Chip label="Read" size="small" variant="outlined" sx={{ color: 'text.disabled', borderColor: '#d1d5db' }} />
            )}
          </Box>
        </Box>

        {/* Message */}
        <Typography
          variant="body2"
          color="text.secondary"
          sx={{ mt: 0.75, lineHeight: 1.6 }}
        >
          {notification.message}
        </Typography>

        {/* Footer */}
        <Typography
          variant="caption"
          color="text.disabled"
          sx={{ mt: 1, display: 'block' }}
        >
          {formatDate(notification.createdAt)}
        </Typography>
      </CardContent>
    </Card>
  )
}
