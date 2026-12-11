import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { retrieveLaunchParams } from '@telegram-apps/sdk'
import App from './App.tsx'

// Инициализация Telegram SDK
try {
  const lp = retrieveLaunchParams()
  console.log('Launch params:', lp)
} catch (e) {
  console.log('Running outside Telegram (dev mode)')
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)