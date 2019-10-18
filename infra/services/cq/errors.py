# Copyright (c) 2011 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Defines ErrorManager and related utility functions."""

import codecs
import contextlib
import functools
import logging
import os
import sys
import threading
import time
import traceback

from infra_libs import ts_mon

from infra_internal.services.cq import alerts


def percent(x, y):
  if not y:
    return 0
  return x * 100 / y


class ConfigurationError(Exception):
  """Configuration issues that prevents startup."""


# CQ translates all exceptions based on Exception into error codes.
# Inherit from BaseException to propagate through such translation.
class SignalInterrupt(BaseException):
  """Exception that indicates being interrupted by a caught signal."""

  def __init__(self, signal_set=None):
    super(SignalInterrupt, self).__init__()
    self.signal_set = signal_set


# CQ translates all exceptions based on Exception into error codes.
# Inherit from BaseException to propagate through such translation.
class SignalQuit(SignalInterrupt):
  """Exception that indicates being sent a SIGQUIT."""

  def __init__(self):
    super(SignalQuit, self).__init__(signal_set=signal.SIGQUIT)


class Error(object):
  """CQ error code."""
  def __init__(self, permanent=False, error_object=None):
    self._permanent = permanent
    self._error_object = error_object

  def __str__(self):
    return '%s error: %s' % (
      'Permanent' if self._permanent else 'Transient',
      self.message)

  def __cmp__(self, e):
    if not isinstance(e, Error):
      return False
    return (self._permanent == e._permanent
        and self._error_object == e.error_object)

  @property
  def permanent(self):
    return self._permanent

  @property
  def transient(self):
    return not self._permanent

  @property
  def message(self):
    if not self._error_object:
      return ''
    u = u'%s' % self._error_object
    return codecs.encode(u, 'ascii', 'replace')

  @property
  def error_object(self):
    return self._error_object


class ErrorManager(object):
  """Thread-safe handling of errors, aggregation, and alerts-based reports."""

  _SUPPRESS_INTERVAL = 15*60

  def __init__(self, manager_name,
               window_duration=10*60,
               threshold=0.1):
    self._name = manager_name
    # Guards all other mutable members below.
    self._lock = threading.Lock()
    self._total_count = 0
    self._error_count = 0
    # dict: error string -> dict{ 'count', 'stacktrace' }
    self._errors = {}
    self._last_window_timestamp = self._now()
    self._window_duration = window_duration
    self._threshold = threshold
    self._last_alert_time = self._now() - self._SUPPRESS_INTERVAL

  def _now(self):
    # For mocking.
    return time.time()

  def _crossed_threshold(self):
    # Check for insufficient data to avoid spurious alerts.
    if self._total_count < 2.0 / self._threshold:
      return False
    return self._error_count > self._total_count * self._threshold

  def _current_window_duration(self, now):
    """Computes the current statistical window duraction."""
    return (2 * (now - self._last_window_timestamp) + self._window_duration) / 2

  def _format_errors(self, message, verbose=False):
    """Pretty-prints the errors DB for the logs and alerts."""
    lines = []
    if verbose:
      for error, stats in sorted(
        self._errors.iteritems(), key=lambda (_, v): v['count'], reverse=True):
        lines.append('Found %d errors: %s\n%s' % (
            stats['count'], error, stats['stacktrace']))

    return '%s %s: %d errors for %d requests (%d%%) ' \
        'within the last %d seconds.%s' % (
      self._name, message, self._error_count, self._total_count,
      percent(self._error_count, self._total_count),
      self._current_window_duration(self._now()),
      '\n' + '\n'.join(lines))

  def _exponential_decay(self):
    self._total_count /= 2
    self._error_count /= 2
    # Iterate over copy; we modify self._errors in flight.
    for error, stats in list(self._errors.iteritems()):
      stats['count'] /= 2
      if not stats['count']:
        self._errors.pop(error, None)

  def _update_stats(self, error, stacktrace):
    """Update statistics for each call.

    Log all errors and raise an alert if necessary.
    """
    now = self._now()
    # Use an exponentially decaying sliding window, so we don't have
    # huge spikes of error rates at the start of a new window.
    if now - self._last_window_timestamp > self._window_duration:
      logging.debug('%s', self._format_errors('Detected'))
      self._last_window_timestamp = now
      self._exponential_decay()
    self._total_count += 1

    if not error:
      return
    self._error_count += 1
    stats = self._errors.setdefault(
        str(error), {'count': 0, 'stacktrace': None})
    stats['count'] += 1
    stats['stacktrace'] = stacktrace

    if not self._crossed_threshold():
      return
    message = self._format_errors('Error rate is too high', verbose=True)
    logging.error(message)
    if now - self._last_alert_time <= self._SUPPRESS_INTERVAL:
      logging.info('The alert has been suppressed.')
      return
    alerts.SendAlert('High error rate in %s' % self._name, message)
    self._last_alert_time = now
    logging.info('The alert has been sent.')

  class _context(object):
    def __init__(self):
      self._error = None

    @property
    def error(self):
      return self._error

  @contextlib.contextmanager
  def track_exceptions(self):
    """Context manager to record and alert on exceptions if any.

    Example usage:
      >>> error_manager = ErorrManager('module')
      >>> try:
            with error_manager.track_exceptions():
              if not something.is_ok():
                raise Exception('to be tracked and re-raised by error_manager')
          except Exception:
            # just handle it, no need to warn/alert on it.

    See also `capture_exceptions` method if you don't want to handle exception.
    """
    ctx = ErrorManager._context()
    stacktrace = None
    try:
      yield ctx
    except Exception as e:
      ctx._error = Error(error_object=e)
      stacktrace = ''.join(traceback.format_stack()) + traceback.format_exc()
      logging.error('%s\n%s', ctx.error, stacktrace)
      raise
    finally:
      with self._lock:
        self._update_stats(ctx.error, stacktrace)

  @contextlib.contextmanager
  def capture_exceptions(self):
    """Context manager to record and alert on all but a few exceptions if any,
    and capture them as strings.

    Exception classes which aren't caught are those CQ itself uses to interrupt
    its operation and quit: SignalInterrupt, SignalQuit, KeyboardInterrupt.

    Example usage:
      >>> error_manager = ErrorManager('module')
      >>> with error_manager.capture_exceptions() as ctx:
            if not something.is_ok():
              raise Exception('to be tracked and captured by error_manager')
      >>> print ctx.error if ctx.error else 'no exceptions captured'
    """
    try:
      with self.track_exceptions() as ctx:
        yield ctx
    except (SignalInterrupt, SignalQuit, KeyboardInterrupt) as err:
      logging.debug('not catching %s', err)
      raise
    except:  # pylint: disable=bare-except
      pass


def capture_exceptions(func):
  """Converts exceptions from function |func| into an error string.

  Exception classes which aren't caught are those CQ itself uses to interrupt
  its operation and quit: SignalInterrupt, SignalQuit, KeyboardInterrupt.

  Also keeps track of errors through self.error_manager.
  Returns (result, error), where error == None means success.
  """
  @functools.wraps(func)
  def wrapper(obj, *args, **kwargs):
    # Ensure that object has the error_manager as expected outside of
    # try block, because otherwise we'd get some kind of attribute error,
    # which will get swallowed by another exception "`ctx` undefined" from
    # inside except block, making it non-obvious what has actually happened.
    error_manager = obj.error_manager
    try:
      with error_manager.track_exceptions() as ctx:
        return func(obj, *args, **kwargs), None
    except (SignalInterrupt, SignalQuit, KeyboardInterrupt) as err:
      logging.debug('not catching %s', err)
      raise
    except:  # pylint: disable=bare-except
      return None, ctx.error
  return wrapper


def track_exceptions(func):
  """Tracks exceptions from function using self.error_manager."""
  @functools.wraps(func)
  def wrapper(obj, *args, **kwargs):
    with obj.error_manager.track_exceptions():
      return func(obj, *args, **kwargs)
  return wrapper


_error_counter = ts_mon.CounterMetric(
   'commit_queue/errors/count', 'Number of errors in CQ.', [
     ts_mon.StringField('type'),
     ts_mon.StringField('filename'),
   ]
)


_cq_dir = os.path.dirname(os.path.abspath(__file__))


def report_error_to_mon(errtype=None):
  """Reports an error to the monitoring pipeline.

  Error is annotated with location (filename and line) from which this function
  is called. The filename is specified as a relative path to CQ directory.

  Args:
    errtype (string): Name of the type of the error. Defaults to the current
        exception class name from sys.exc_info. If called without errtype
        outside of the except clause, it is set to the "unknown_error" value.
  """
  # Get filename and line from which this function was called.
  caller_filename, caller_line, _, _ = traceback.extract_stack(limit=2)[0]
  caller_filename = os.path.relpath(os.path.abspath(caller_filename), _cq_dir)

  if not errtype:
    exc_type, _, _ = sys.exc_info()
    if not exc_type:
      alerts.SendWarning(
          'report_error_to_mon was called incorrectly',
          'report_error_to_mon was called at %s:%d outside of the except '
          'clause without passing errtype arg' % (caller_filename, caller_line))
      return
    errtype = exc_type.__name__

  logging.warn('Reporting %s in %s to monitoring', errtype, caller_filename)
  _error_counter.increment_by(1, {
    'type': errtype,
    'filename': caller_filename,
    # We don't report line here to avoid high cardinality of the field due to
    # changes to the CQ source code.
  })
