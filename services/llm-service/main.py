import asyncio
import logging
import os

from grpc_server import serve

logger = logging.getLogger(__name__)


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    logger.info("🤖 Starting Chat Demo LLM gRPC service...")
    
    try:
        asyncio.run(serve())
    except KeyboardInterrupt:
        logger.info("Service stopped by user")
    except Exception as e:
        logger.error(f"Service failed: {e}")
        raise