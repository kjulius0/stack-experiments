import asyncio
import logging
from typing import AsyncIterator

import grpc
from grpc import aio

from llm_pb2 import MessageRequest, MessageChunk, HealthRequest, HealthResponse
from llm_pb2_grpc import LLMServiceServicer, add_LLMServiceServicer_to_server
from llm_service import (
    store_message, 
    get_hardcoded_llm_response, 
    stream_response_tokens,
    get_database_session
)

logger = logging.getLogger(__name__)


class LLMService(LLMServiceServicer):
    """gRPC service implementation for LLM functionality"""
    
    async def SendMessage(
        self, 
        request: MessageRequest, 
        context: grpc.aio.ServicerContext
    ) -> AsyncIterator[MessageChunk]:
        """Process a message and return streaming response"""
        try:
            logger.info(f"Received message from user {request.user_id}: {request.content[:50]}...")
            
            # Store the message in the database
            with get_database_session() as session:
                stored_message = store_message(session, request.content, request.user_id)
                logger.info(f"Stored message with ID: {stored_message.id}")
            
            # Get the hardcoded response
            response_text = await get_hardcoded_llm_response()
            
            # Stream the response token by token
            async for token, is_final in stream_response_tokens(response_text):
                chunk = MessageChunk(text=token, is_final=is_final)
                yield chunk
            
            logger.info(f"Completed streaming response to user {request.user_id}")
            
        except Exception as e:
            logger.error(f"Error processing message: {e}")
            # Send error as final chunk
            error_chunk = MessageChunk(
                text=f"Error processing message: {str(e)}", 
                is_final=True
            )
            yield error_chunk
            
    async def Health(
        self, 
        request: HealthRequest, 
        context: grpc.aio.ServicerContext
    ) -> HealthResponse:
        """Health check endpoint"""
        return HealthResponse(
            status="SERVING",
            version="1.0.0"
        )


async def serve():
    """Start the gRPC server"""
    server = aio.server()
    add_LLMServiceServicer_to_server(LLMService(), server)
    
    listen_addr = "[::]:50051"
    server.add_insecure_port(listen_addr)
    
    logger.info(f"🚀 LLM gRPC server ready on {listen_addr}")
    logger.info("🔄 Ready to process streaming chat requests")
    await server.start()
    
    try:
        await server.wait_for_termination()
    except KeyboardInterrupt:
        logger.info("Shutting down gRPC server...")
        await server.stop(grace=5.0)


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    asyncio.run(serve())