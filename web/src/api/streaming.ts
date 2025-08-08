import type { RawAxiosRequestConfig } from 'axios'

// Generic streaming handler interface
export interface StreamingHandler<TData = string> {
  onMessage: (data: TData) => void
  onError: (error: string) => void
  onEnd: () => void
  onConnect?: () => void
}

// Request arguments from OpenAPI parameter creators
export interface RequestArgs {
  url: string
  options: RawAxiosRequestConfig
}

// Type for OpenAPI parameter creator functions
export type ParameterCreator<TParams> = (
  ...args: TParams extends any[] ? TParams : [TParams]
) => Promise<RequestArgs>

/**
 * Generic streaming client that converts OpenAPI parameter creators
 * into Server-Sent Events streaming calls
 */
export class StreamingClient {
  /**
   * Create a streaming call from any OpenAPI parameter creator function
   * 
   * @param paramCreator - OpenAPI parameter creator function (e.g., ChatApiAxiosParamCreator().apiChatStreamGet)
   * @returns Function that performs streaming call with typed parameters
   */
  static createStreamingCall<TParams extends any[]>(
    paramCreator: (...args: TParams) => Promise<RequestArgs>
  ): (...args: [...TParams, StreamingHandler]) => Promise<void> {
    
    return async (...args) => {
      // Extract handler (always the last parameter)
      const handler = args[args.length - 1] as StreamingHandler
      
      // Extract parameters (everything except the last parameter)
      const params = args.slice(0, -1) as TParams
      
      try {
        // Use OpenAPI parameter creator to build request
        const requestArgs = await paramCreator(...params)
        
        // Convert Axios config to Fetch config
        const fetchHeaders: HeadersInit = {}
        
        // Safely convert Axios headers to fetch headers
        if (requestArgs.options.headers) {
          Object.entries(requestArgs.options.headers).forEach(([key, value]) => {
            if (typeof value === 'string') {
              (fetchHeaders as Record<string, string>)[key] = value
            }
          })
        }
        
        const fetchConfig: RequestInit = {
          method: requestArgs.options.method || 'GET',
          headers: {
            ...fetchHeaders,
            'Accept': 'text/event-stream',
            'Cache-Control': 'no-cache'
          }
        }
        
        // Perform streaming fetch call
        await StreamingClient.performStreamingFetch(
          requestArgs.url,
          fetchConfig,
          handler
        )
        
      } catch (error) {
        const errorMessage = error instanceof Error ? error.message : 'Unknown streaming error'
        handler.onError(errorMessage)
      }
    }
  }
  
  /**
   * Perform the actual streaming fetch call and parse SSE events
   */
  private static async performStreamingFetch(
    url: string,
    config: RequestInit,
    handler: StreamingHandler
  ): Promise<void> {
    const response = await fetch(url, config)
    
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`)
    }
    
    const reader = response.body?.getReader()
    if (!reader) {
      throw new Error('No response body reader available')
    }
    
    // Call connect handler if provided
    handler.onConnect?.()
    
    const decoder = new TextDecoder()
    let buffer = ''
    
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      
      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || '' // Keep incomplete line in buffer
      
      // Process lines immediately as they arrive
      if (lines.length > 0) {
        await StreamingClient.parseSSELines(lines, handler)
      }
    }
  }
  
  /**
   * Parse SSE lines and call appropriate handlers
   */
  private static async parseSSELines(
    lines: string[],
    handler: StreamingHandler
  ): Promise<void> {
    let currentEvent = ''
    let currentData = ''
    
    for (const line of lines) {
      if (line.startsWith('event: ')) {
        currentEvent = line.slice(7).trim()
      } else if (line.startsWith('data: ')) {
        currentData = line.slice(6) // Don't trim - preserve spaces
      } else if (line === '') {
        // Empty line indicates end of SSE message
        if (currentEvent) {
          await StreamingClient.handleSSEEvent(currentEvent, currentData, handler)
        }
        // Reset for next message
        currentEvent = ''
        currentData = ''
      }
    }
  }
  
  /**
   * Handle individual SSE events
   */
  private static async handleSSEEvent(
    eventType: string,
    data: string,
    handler: StreamingHandler
  ): Promise<void> {
    switch (eventType) {
      case 'message':
        handler.onMessage(data)
        break
      case 'error':
        handler.onError(data)
        break
      case 'end':
        handler.onEnd()
        break
      case 'connect':
        handler.onConnect?.()
        break
    }
  }
}

/**
 * Convenience function to create streaming calls with better TypeScript inference
 */
export function createStreamingCall<TParams extends any[]>(
  paramCreator: (...args: TParams) => Promise<RequestArgs>
) {
  return StreamingClient.createStreamingCall(paramCreator)
}