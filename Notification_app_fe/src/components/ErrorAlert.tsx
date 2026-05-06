import React from 'react'
import { Alert, AlertTitle, Button, Box } from '@mui/material'
import RefreshIcon from '@mui/icons-material/Refresh'

interface Props {
  message: string
  onRetry?: () => void
}

export default function ErrorAlert({ message, onRetry }: Props) {
  return (
    <Box sx={{ my: 3 }}>
      <Alert
        severity="error"
        action={
          onRetry && (
            <Button
              color="inherit"
              size="small"
              startIcon={<RefreshIcon />}
              onClick={onRetry}
            >
              Retry
            </Button>
          )
        }
      >
        <AlertTitle>Something went wrong</AlertTitle>
        {message}
      </Alert>
    </Box>
  )
}
