# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""add hostname to android_devices

Revision ID: 9848712f344e
Revises: e024d8b511cf
Create Date: 2025-07-22 14:33:56.312488+00:00

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa

# revision identifiers, used by Alembic.
revision: str = '9848712f344e'
down_revision: Union[str, None] = 'e024d8b511cf'
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
  op.add_column('android_devices',
                sa.Column('hostname', sa.String, nullable=True))


def downgrade() -> None:
  op.drop_column('android_devices', 'hostname')
