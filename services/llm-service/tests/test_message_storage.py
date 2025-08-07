import pytest
import asyncio
from datetime import datetime
from unittest.mock import AsyncMock, MagicMock, patch
from uuid import uuid4

from sqlmodel import SQLModel, create_engine, Session, select
from models import Message, User


class TestMessageStorage:
    
    @pytest.fixture
    def db_session(self):
        """Create a test database session with in-memory SQLite"""
        from sqlmodel import create_engine
        engine = create_engine("sqlite:///:memory:")
        SQLModel.metadata.create_all(engine)
        
        with Session(engine) as session:
            # Create a test user
            test_user = User(
                id=str(uuid4()),
                email="test@example.com",
                isCustomer=True,
                createdAt=datetime.utcnow()
            )
            session.add(test_user)
            session.commit()
            session.refresh(test_user)
            
            yield session, test_user.id
    
    def test_store_message_creates_database_record(self, db_session):
        """Test that store_message creates a record in the database"""
        session, user_id = db_session
        
        # This will be our function under test (to be implemented)
        from llm_service import store_message
        
        # Arrange
        message_content = "Hello, this is a test message"
        
        # Act
        result = store_message(session, message_content, user_id)
        
        # Assert
        assert result is not None, "store_message should return the created message"
        assert result.content == message_content, f"Expected '{message_content}', got '{result.content}'"
        assert result.userId == user_id, f"Expected user_id '{user_id}', got '{result.userId}'"
        assert result.id is not None, "Message should have an ID"
        assert result.createdAt is not None, "Message should have a creation timestamp"
        
        # Verify it's actually in the database
        stored_message = session.get(Message, result.id)
        assert stored_message is not None, "Message should be persisted in database"
        assert stored_message.content == message_content, "Stored message content should match"
    
    def test_store_message_generates_unique_ids(self, db_session):
        """Test that each stored message gets a unique ID"""
        session, user_id = db_session
        from llm_service import store_message
        
        # Arrange & Act
        message1 = store_message(session, "First message", user_id)
        message2 = store_message(session, "Second message", user_id)
        
        # Assert
        assert message1.id != message2.id, "Each message should have a unique ID"
        assert message1.createdAt is not None, "First message should have timestamp"
        assert message2.createdAt is not None, "Second message should have timestamp"
    
    def test_store_message_handles_empty_content(self, db_session):
        """Test that store_message handles empty content"""
        session, user_id = db_session
        from llm_service import store_message
        
        # Arrange & Act
        result = store_message(session, "", user_id)
        
        # Assert
        assert result is not None, "Should handle empty content"
        assert result.content == "", "Should store empty content as-is"
        assert result.userId == user_id, "Should still associate with user"
    
    def test_store_message_handles_long_content(self, db_session):
        """Test that store_message handles very long content"""
        session, user_id = db_session
        from llm_service import store_message
        
        # Arrange
        long_content = "This is a very long message. " * 1000  # 30,000+ characters
        
        # Act
        result = store_message(session, long_content, user_id)
        
        # Assert
        assert result is not None, "Should handle long content"
        assert result.content == long_content, "Should store full long content"
        assert len(result.content) > 10000, "Content should be preserved in full"
    
    def test_store_message_handles_special_characters(self, db_session):
        """Test that store_message handles special characters and Unicode"""
        session, user_id = db_session
        from llm_service import store_message
        
        # Arrange
        special_content = "Hello 🌍! Special chars: <>&\"' and unicode: café naïve résumé 中文"
        
        # Act
        result = store_message(session, special_content, user_id)
        
        # Assert
        assert result is not None, "Should handle special characters"
        assert result.content == special_content, "Should preserve special characters exactly"
    
    
    def test_store_message_commits_transaction(self, db_session):
        """Test that store_message commits the transaction"""
        session, user_id = db_session
        from llm_service import store_message
        
        # Arrange
        message_content = "Transaction test message"
        
        # Act
        result = store_message(session, message_content, user_id)
        
        # Assert - query in a new session to verify persistence
        new_session = Session(session.bind)
        persisted_message = new_session.get(Message, result.id)
        assert persisted_message is not None, "Message should be committed and persisted"
        assert persisted_message.content == message_content, "Content should be persisted correctly"
        new_session.close()
    
    def test_get_user_messages_returns_user_messages(self, db_session):
        """Test that we can retrieve messages for a specific user"""
        session, user_id = db_session
        from llm_service import store_message, get_user_messages
        
        # Arrange - create some messages
        message1 = store_message(session, "First message", user_id)
        message2 = store_message(session, "Second message", user_id)
        
        # Act
        user_messages = get_user_messages(session, user_id)
        
        # Assert
        assert len(user_messages) == 2, f"Expected 2 messages, got {len(user_messages)}"
        message_ids = [msg.id for msg in user_messages]
        assert message1.id in message_ids, "Should include first message"
        assert message2.id in message_ids, "Should include second message"
        
        # Messages should be ordered by creation time (most recent first)
        assert user_messages[0].createdAt >= user_messages[1].createdAt, "Messages should be ordered by creation time"
    
    def test_get_user_messages_returns_empty_for_no_messages(self, db_session):
        """Test that get_user_messages returns empty list for user with no messages"""
        session, user_id = db_session
        from llm_service import get_user_messages
        
        # Act
        user_messages = get_user_messages(session, user_id)
        
        # Assert
        assert user_messages == [], "Should return empty list for user with no messages"