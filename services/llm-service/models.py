from datetime import datetime
from typing import List, Optional

from sqlalchemy import Boolean, Column, DateTime, ForeignKeyConstraint, Index, Integer, PrimaryKeyConstraint, String, Text, text
from sqlalchemy.dialects.postgresql import TIMESTAMP
from sqlmodel import Field, Relationship, SQLModel

class User(SQLModel, table=True):
    __tablename__ = 'User'
    __table_args__ = (
        PrimaryKeyConstraint('id', name='User_pkey'),
        Index('User_email_key', 'email', unique=True)
    )

    id: str = Field(sa_column=Column('id', Text, primary_key=True))
    email: str = Field(sa_column=Column('email', Text))
    createdAt: datetime = Field(sa_column=Column('createdAt', TIMESTAMP(precision=3), server_default=text('CURRENT_TIMESTAMP')))
    isCustomer: bool = Field(sa_column=Column('isCustomer', Boolean, server_default=text('false')))

    AuthSession: List['AuthSession'] = Relationship(back_populates='User_')
    Message: List['Message'] = Relationship(back_populates='User_')


class PrismaMigrations(SQLModel, table=True):
    __tablename__ = '_prisma_migrations'
    __table_args__ = (
        PrimaryKeyConstraint('id', name='_prisma_migrations_pkey'),
    )

    id: str = Field(sa_column=Column('id', String(36), primary_key=True))
    checksum: str = Field(sa_column=Column('checksum', String(64)))
    migration_name: str = Field(sa_column=Column('migration_name', String(255)))
    started_at: datetime = Field(sa_column=Column('started_at', DateTime(True), server_default=text('now()')))
    applied_steps_count: int = Field(sa_column=Column('applied_steps_count', Integer, server_default=text('0')))
    finished_at: Optional[datetime] = Field(default=None, sa_column=Column('finished_at', DateTime(True)))
    logs: Optional[str] = Field(default=None, sa_column=Column('logs', Text))
    rolled_back_at: Optional[datetime] = Field(default=None, sa_column=Column('rolled_back_at', DateTime(True)))


class AuthSession(SQLModel, table=True):
    __tablename__ = 'AuthSession'
    __table_args__ = (
        ForeignKeyConstraint(['userId'], ['User.id'], ondelete='CASCADE', onupdate='CASCADE', name='AuthSession_userId_fkey'),
        PrimaryKeyConstraint('id', name='AuthSession_pkey'),
        Index('AuthSession_token_key', 'token', unique=True)
    )

    id: str = Field(sa_column=Column('id', Text, primary_key=True))
    userId: str = Field(sa_column=Column('userId', Text))
    token: str = Field(sa_column=Column('token', Text))
    expiresAt: datetime = Field(sa_column=Column('expiresAt', TIMESTAMP(precision=3)))
    createdAt: datetime = Field(sa_column=Column('createdAt', TIMESTAMP(precision=3), server_default=text('CURRENT_TIMESTAMP')))

    User_: Optional['User'] = Relationship(back_populates='AuthSession')


class Message(SQLModel, table=True):
    __tablename__ = 'Message'
    __table_args__ = (
        ForeignKeyConstraint(['userId'], ['User.id'], ondelete='CASCADE', onupdate='CASCADE', name='Message_userId_fkey'),
        PrimaryKeyConstraint('id', name='Message_pkey')
    )

    id: str = Field(sa_column=Column('id', Text, primary_key=True))
    content: str = Field(sa_column=Column('content', Text))
    userId: str = Field(sa_column=Column('userId', Text))
    createdAt: datetime = Field(sa_column=Column('createdAt', TIMESTAMP(precision=3), server_default=text('CURRENT_TIMESTAMP')))

    User_: Optional['User'] = Relationship(back_populates='Message')
