# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

# A query may look like "A B OR C (D OR F)" where segments are joined with
# either AND or OR. OR is explicitly written. AND is implied via space.
# This section below will deconstruct a query into a collection of subqueries
# where each subquery does not contain OR statements. Using the example above
# the deconstructed collection of subqueries should be:
# ['A B', 'C D' 'C F'].
#
# The following takes a recursive approach with this mindset:
# 1. A query can be split by its ORs, if any.
# 2. Resulting segments from the split should be splittable by ANDs, if any.


# This is the entry point
def get_sub_queries(query):
  # type: (str) -> Sequence[str]
  """Parse a query into its sub queries."""
  # Verify query has balanced number of parenthesis
  stack = 0
  for char in query:
    if char == '(':
      stack += 1
    if char == ')':
      if stack > 0:
        stack -= 1
      else:
        raise Exception('Unbalanced arenthesis')
  if stack != 0:
    raise Exception('Unbalanced parenthesis')

  return get_OR_queries(query)


def get_OR_queries(query):
  # type: (str) -> Sequence[str]
  """Find a query's subqueries by its OR-split segments.

    Split into top level OR-joinable segments.
    Get each segment's query value then join.
  """
  if '(' not in query and ')' not in query:
    segments = query.split(' OR ')
    return [segment.strip() for segment in segments]

  segments = split_OR_queries(query)
  output = []
  for segment in segments:
    segment_query = get_AND_queries(segment)
    output.extend(segment_query)

  return output


def get_AND_queries(query):
  # type: (str) -> Sequence[str]
  """Find a query's subqueries by its AND-split segments.

    Split into top level AND-joinable segments.
    Join plain text segments.
    Join parethensis segments, which may contain OR.
  """
  if '(' not in query and ')' not in query:
    return [query]
  else:
    nonparens_segments = get_nonparens_segments(query)
    parens_segments = get_parens_segments(query)

    output = [' '.join(nonparens_segments)]
    for segment in parens_segments:
      segment_query = get_OR_queries(segment)
      output = _MultiplySubqueries(output, segment_query)

    return output


# Helper methods:


def get_parens_segments(query):
  # type: (str) -> Sequence[str]
  """Get segments that are in top-level parenthesis."""
  output = []
  stack_size = 0
  parens_segment = ''
  for index, char in enumerate(query):
    if char == ')':
      stack_size -= 1
      if stack_size == 0:
        output.append(parens_segment.strip())
        parens_segment = ''
    if stack_size >= 1:
      parens_segment += query[index]
    if char == '(':
      stack_size += 1
  return output


def get_nonparens_segments(query):
  # type: (str) -> Sequence[str]
  """Get segments that are not in top-level parenthesis."""
  output = []
  stack_size = 0
  segment = ''
  for index, char in enumerate(query):
    if char == '(':
      stack_size += 1
      if len(segment.strip()) > 0:
        output.append(segment.strip())
        segment = ''
    if stack_size == 0:
      segment += query[index]
    if char == ')':
      stack_size -= 1
  segment = segment.strip()
  if len(segment):
    output.append(segment.strip())
  return output


def replace_parens(query):
  # type: (str) -> str
  """Replace top level parenthesis with placeholder character."""
  output = ''
  stack_size = 0
  for index, char in enumerate(query):
    if char == '(':
      stack_size += 1
    if stack_size == 0:
      output += query[index]
    if stack_size >= 1:
      output += '^'
    if char == ')':
      stack_size -= 1
  return output


def split_OR_queries(query):
  # type: (str) -> Sequence[str]
  """Split top level OR segments.

    Replace top level parenthesis elements with ^ characters.
    Split replaced query by ' OR '
    Use the split placeholder segments to find the correct position of split
      and construct each segment.
  """
  no_parens_query = replace_parens(query)
  split_queries = no_parens_query.split(' OR ')

  position = 0
  segments = []
  for placeholder in split_queries:
    start_idx = position
    end_idx = len(placeholder) + start_idx
    segments.append(query[start_idx:end_idx].strip())
    position = end_idx + 4
  return segments


def _MultiplySubqueries(a, b):
  # type (Sequence[str], Sequence[str]) -> Sequence[str]
  """Helper to AND subqueries from two separate lists.

  Args:
    a: First list of subqueries.
    b: Second list of subqueries.

  Returns:
    List with n x m subqueries.
  """
  if not len(a):
    return b
  if not len(b):
    return a
  res = []
  for q1 in a:
    for q2 in b:
      # AND two subqueries together by concatenating them.
      query = (q1.strip() + ' ' + q2.strip()).strip()
      res.append(query)
  return res
