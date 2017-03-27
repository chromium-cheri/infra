# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from components import utils


class NumberSequence(ndb.Model):
  """A named number sequence.

  Entity key:
    ID is the name of the sequence.
    NumberSequence has no parent.
  """
  # Next number in the sequence.
  next_number = ndb.IntegerProperty(default=1)


@ndb.tasklet
def generate_async(seq_name, count):
  """Generates sequence numbers.

  Supports up to 5 QPS. If we need more, we will need to implement something
  more advanced.

  Args:
    name: name of the sequence.
    count: number of sequence numbers to allocate.

  Returns:
    The generated number. For a returned number i, numbers [i, i+count) can be
    used by the caller.
  """
  @ndb.transactional_tasklet
  def txn():
    seq = (
      (yield NumberSequence.get_by_id_async(seq_name))
      or NumberSequence(id=seq_name))
    result = seq.next_number
    seq.next_number += count
    yield seq.put_async()
    raise ndb.Return(result)

  started = utils.utcnow()
  number = yield txn()
  ellapsed = utils.utcnow() - started
  if ellapsed.total_seconds() > 1:  # pragma: no cover
    logging.error(
        'sequence number generation took > 1s\n'
        'it took %s\n'
        'sequence: %s',
        ellapsed, seq_name)
  else:
    logging.info('sequence number generation took %s', ellapsed)
  raise ndb.Return(number)
