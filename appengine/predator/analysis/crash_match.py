# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os

from collections import defaultdict
from collections import namedtuple


class CrashedGroup(namedtuple('CrashedGroup', ['value'])):
  """Represents a crashed group.

  Properties:
    value (str): The content of crashed group, for example, 'crashed_file_name',
      'crashed_directory'.
    name (str): The class name of the crashed group. It is mainly used by
      sub classes to return the their class names, for example,
      'CrashedComponent', 'CrashedDirectory'.
  """
  __slots__ = ()

  @property
  def name(self):  # pragma: no cover
    return self.__class__.__name__

  def AssociationReason(self, touched_files, frame_infos):
    """Association of suspected cl and stacktrace under the crashed group.

    The association happens when a suspected cl touched files under the
    crashed group, and there are also frames in the stacktrace associated with
    this group.
    """
    raise NotImplementedError()


class CrashedFile(CrashedGroup):
  """Represents a crashed file in stacktrace."""

  def AssociationReason(self, touched_files, frame_infos):  # pragma: no cover.
    """Association of suspected cl and stacktrace under the crashed file.

    The association happens when a suspected cl touched files, which also appear
    in the stacktrace.
    """
    assert len(touched_files) == 1
    return 'Suspected changelist touched file ' % os.path.basename(
        touched_files[0].new_path)


class CrashedDirectory(CrashedGroup):
  """Represents a crashed directory, which has crashed files in stacktrace."""

  def AssociationReason(self, touched_files, frame_infos):  # pragma: no cover.
    """Association of suspected cl and stacktrace under the crashed directory.

    The association happens when a suspected cl touched files under the
    directory, which also appear in the stacktrace.
    """
    plural = len(touched_files) > 1

    return ('Suspected changelist touched file%s in the directory %s, '
            'which appear%s in the stacktrace' % (
                's' if plural else '', self.value, '' if plural else 's'))


class CrashedComponent(CrashedGroup):
  """Represents a crashed component, for example, 'Blink>DOM'."""

  def AssociationReason(self, touched_files, frame_infos):  # pragma: no cover.
    """Association of suspected cl and stacktrace under the crashed component.

    The association happens when a suspected cl touched files under the
    component, which also appear in the stacktrace.
    """
    plural = len(touched_files) > 1

    return ('Suspected changelist touched file%s in the component %s, '
            'which appear%s in the stacktrace' % (
                's' if plural else '', self.value, '' if plural else 's'))


# TODO(wrengr): it's not clear why the ``priority`` is stored at all,
# given that every use in this file discards it. ``Result.file_to_stack_infos``
# should just store pointers directly to the frames themselves rather
# than needing this intermediate object.
# TODO(http://crbug.com/644476): this class needs a better name.
class FrameInfo(namedtuple('FrameInfo', ['frame', 'priority'])):
  """Represents a frame and information of the ``CallStack`` it belongs to."""

  __slots__ = ()


class CrashMatch(namedtuple('CrashMatch',
                            ['crashed_group', 'touched_files', 'frame_infos'])):

  """Represents a match between touched files with frames in stacktrace.

  The ``touched_files`` and ``frame_infos`` are matched under the same
  ``crashed_group``, for example, CrashedFile('file.cc') or
  CrashedDirectory('dir/').
  """
  __slots__ = ()

  def __str__(self):  # pragma: no cover
    return self.crashed_group.AssociationReason(self.touched_files,
                                                self.frame_infos)
