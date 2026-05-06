import React from 'react'
import type { AppProps } from 'next/app'
import { ThemeProvider, CssBaseline } from '@mui/material'
import theme from '@/theme/theme'
import NavBar from '@/components/NavBar'
import Head from 'next/head'

export default function App({ Component, pageProps }: AppProps) {
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Head>
        <title>CampusNotify</title>
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="description" content="Campus notification platform for placements, results and events" />
      </Head>
      <NavBar />
      <Component {...pageProps} />
    </ThemeProvider>
  )
}
