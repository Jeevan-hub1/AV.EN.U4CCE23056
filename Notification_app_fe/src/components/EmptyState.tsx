import React from 'react'
import { Box, Typography } from '@mui/material'
import NotificationsOffIcon from '@mui/icons-material/NotificationsOff'

interface Props {
  message?: string
}

export default function EmptyState({ message = 'No notifications found.' }: Props) {
  return (
    <Box
      display="flex"
      flexDirection="column"
      alignItems="center"
      justifyContent="center"
      py={8}
      gap={2}
    >
      <NotificationsOffIcon sx={{ fontSize: 56, color: 'text.disabled' }} />
      <Typography variant="body1" color="text.secondary">
        {message}
      </Typography>
    </Box>
  )
}
