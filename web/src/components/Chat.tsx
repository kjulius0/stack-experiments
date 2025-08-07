import { useState, useRef } from 'react'

const API_URL = 'http://localhost:8000'

interface ChatProps {
  token: string | null
}

function Chat({ token }: ChatProps) {
  const [inputMessage, setInputMessage] = useState('')
  const [streamedText, setStreamedText] = useState('')
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState('')
  const textBuffer = useRef('')

  const handleSendMessage = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!inputMessage.trim() || !token) return

    textBuffer.current = ''
    setStreamedText('')
    setIsLoading(true)
    setError('')

    try {
      const response = await fetch(`${API_URL}/api/chat/stream?message=${encodeURIComponent(inputMessage)}`, {
        method: 'GET',
        headers: {
          'Authorization': `Bearer ${token}`,
          'Accept': 'text/event-stream',
          'Cache-Control': 'no-cache'
        }
      })

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const reader = response.body?.getReader()
      if (!reader) {
        throw new Error('No response body reader available')
      }

      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        
        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''
        
        let currentEvent = ''
        let currentData = ''
        
        for (const line of lines) {
          if (line.startsWith('event: ')) {
            currentEvent = line.slice(7).trim()
          } else if (line.startsWith('data: ')) {
            currentData = line.slice(6)
          } else if (line === '') {
            if (currentEvent === 'message') {
              console.log('Adding to stream:', JSON.stringify(currentData))
              textBuffer.current += currentData
              setStreamedText(textBuffer.current)
            } else if (currentEvent === 'end') {
              break
            } else if (currentEvent === 'error') {
              setError('Stream error occurred')
              break
            }
            currentEvent = ''
            currentData = ''
          }
        }
      }
    } catch (err) {
      console.error('Stream error:', err)
      setError('Failed to stream message')
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div style={{ padding: '20px', maxWidth: '600px', margin: '0 auto' }}>
      <form onSubmit={handleSendMessage} style={{ marginBottom: '20px' }}>
        <input
          type="text"
          value={inputMessage}
          onChange={(e) => setInputMessage(e.target.value)}
          placeholder="Type your message..."
          disabled={isLoading}
          style={{ width: '400px', padding: '8px', marginRight: '10px' }}
        />
        <button 
          type="submit" 
          disabled={isLoading || !inputMessage.trim()}
          style={{ padding: '8px 16px' }}
        >
          {isLoading ? 'Streaming...' : 'Send'}
        </button>
      </form>
      
      {error && (
        <div style={{ color: 'red', marginBottom: '20px' }}>{error}</div>
      )}
      
      <div style={{ 
        border: '1px solid #ccc', 
        padding: '15px', 
        minHeight: '200px',
        backgroundColor: '#f9f9f9',
        whiteSpace: 'pre-wrap',
        fontFamily: 'monospace'
      }}>
        {streamedText || (isLoading ? 'Streaming...' : 'Response will appear here')}
      </div>
    </div>
  )
}

export default Chat