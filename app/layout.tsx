import type { ReactNode } from 'react'

export const metadata = {
  title: 'Next.js Go Route Handlers Demo',
  description: 'route.go examples for Next.js 16.5',
}

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body suppressHydrationWarning style={{ fontFamily: 'system-ui, sans-serif', maxWidth: 760, margin: '40px auto', padding: '0 16px', lineHeight: 1.5 }}>
        {children}
      </body>
    </html>
  )
}
