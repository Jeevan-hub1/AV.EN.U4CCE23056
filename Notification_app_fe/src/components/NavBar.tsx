/**
 * NavBar — top navigation bar with links to both pages.
 */
import React from 'react'
import {
  AppBar,
  Toolbar,
  Typography,
  Button,
  Box,
  useTheme,
  useMediaQuery,
  IconButton,
  Tooltip,
} from '@mui/material'
import NotificationsIcon from '@mui/icons-material/Notifications'
import StarIcon from '@mui/icons-material/Star'
import Link from 'next/link'
import { useRouter } from 'next/router'

export default function NavBar() {
  const router = useRouter()
  const theme = useTheme()
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'))

  const isActive = (path: string) => router.pathname === path

  return (
    <AppBar position="sticky" elevation={0} sx={{ borderBottom: '1px solid #e5e7eb', backgroundColor: '#fff' }}>
      <Toolbar sx={{ justifyContent: 'space-between', px: { xs: 2, sm: 4 } }}>
        {/* Brand */}
        <Box display="flex" alignItems="center" gap={1}>
          <NotificationsIcon sx={{ color: 'primary.main' }} />
          <Typography
            variant="h6"
            sx={{ color: 'text.primary', fontWeight: 700, letterSpacing: '-0.3px' }}
          >
            {'CampusNotify'}
          </Typography>
        </Box>

        {/* Nav links */}
        <Box display="flex" gap={1}>
          {isMobile ? (
            <>
              <Tooltip title="All Notifications">
                <IconButton
                  component={Link}
                  href="/"
                  sx={{ color: isActive('/') ? 'primary.main' : 'text.secondary' }}
                >
                  <NotificationsIcon />
                </IconButton>
              </Tooltip>
              <Tooltip title="Priority Inbox">
                <IconButton
                  component={Link}
                  href="/priority"
                  sx={{ color: isActive('/priority') ? '#7c3aed' : 'text.secondary' }}
                >
                  <StarIcon />
                </IconButton>
              </Tooltip>
            </>
          ) : (
            <>
              <Button
                component={Link}
                href="/"
                startIcon={<NotificationsIcon />}
                variant={isActive('/') ? 'contained' : 'text'}
                color="primary"
                size="small"
              >
                All Notifications
              </Button>
              <Button
                component={Link}
                href="/priority"
                startIcon={<StarIcon />}
                variant={isActive('/priority') ? 'contained' : 'text'}
                size="small"
                sx={
                  isActive('/priority')
                    ? { backgroundColor: '#7c3aed', '&:hover': { backgroundColor: '#6d28d9' } }
                    : { color: '#7c3aed' }
                }
              >
                Priority Inbox
              </Button>
            </>
          )}
        </Box>
      </Toolbar>
    </AppBar>
  )
}
