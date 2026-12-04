'use client'

import { useState } from 'react'

const endpoints = [
  { label: 'Hello (JSON)', path: '/api/hello' },
  { label: 'List items', path: '/api/items' },
  { label: 'Catch-all params', path: '/api/docs/guides/a%2Fb/intro' },
  { label: 'Hash in Go', path: '/api/hash/go?rounds=20000' },
  { label: 'Hash in Node.js', path: '/api/hash/ts?rounds=20000' },
]

export default function Home() {
  const [output, setOutput] = useState('Pick an endpoint.')
  const [streamText, setStreamText] = useState('')

  async function call(path: string) {
    const started = performance.now()
    const res = await fetch(path)
    const text = await res.text()
    const ms = (performance.now() - started).toFixed(1)
    setOutput(`${res.status} ${path} (${ms} ms)\n\n${text}`)
  }

  async function addItem() {
    const res = await fetch('/api/items', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: `Item ${new Date().toLocaleTimeString()}` }),
    })
    setOutput(`${res.status} POST /api/items\n\n${await res.text()}`)
  }

  async function stream() {
    setStreamText('')
    const res = await fetch('/api/stream')
    const reader = res.body!.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      const events = buffer.split('\n\n')
      buffer = events.pop() ?? ''
      for (const event of events) {
        const data = event.replace(/^data: /, '')
        if (data === '[DONE]') return
        setStreamText((prev) => (prev ? `${prev} ${data}` : data))
      }
    }
  }

  return (
    <main>
      <h1>Next.js Go Route Handlers</h1>
      <p>This page is React on Node.js. Every button below calls a <code>route.go</code> handler, except the Node.js hash.</p>

      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
        {endpoints.map((e) => (
          <button key={e.path} onClick={() => call(e.path)}>{e.label}</button>
        ))}
        <button onClick={addItem}>Add item (POST)</button>
        <button onClick={stream}>Stream (SSE)</button>
      </div>

      <h2>Stream</h2>
      <p>{streamText || '—'}</p>

      <h2>Response</h2>
      <pre style={{ background: '#f4f4f5', padding: 16, overflowX: 'auto', whiteSpace: 'pre-wrap' }}>{output}</pre>
    </main>
  )
}
