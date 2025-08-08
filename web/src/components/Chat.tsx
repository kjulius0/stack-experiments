import { useState, useRef } from 'react'
import { callStreamingEndpoint, Endpoints } from '../api/config'

function Chat() {
  const [inputMessage, setInputMessage] = useState('')
  const [streamedText, setStreamedText] = useState('')
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState('')
  const textAccumulatorRef = useRef('')

  const handleSendMessage = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!inputMessage.trim()) return

    textAccumulatorRef.current = ''
    setStreamedText('')
    setIsLoading(true)
    setError('')

    try {
      // Clean, intuitive streaming call
      await callStreamingEndpoint(
        Endpoints.apiChatStreamGet,
        {
          onMessage: (chunk: string) => {
            textAccumulatorRef.current += chunk
            setStreamedText(textAccumulatorRef.current)
          },
          onError: (errorMessage: string) => {
            setError(errorMessage)
          },
          onEnd: () => {
            // stream complete
          },
          onConnect: () => {
            // handle conn event
          }
        },
        inputMessage
      )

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
