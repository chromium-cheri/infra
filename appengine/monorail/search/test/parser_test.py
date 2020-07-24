# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import unittest

from search import parser


class ParserTest(unittest.TestCase):

  def test_get_sub_queries(self):
    input_str = 'A'
    result = parser.get_sub_queries(input_str)
    self.assertEqual(result, ['A'])

    input_str = '(A)'
    result = parser.get_sub_queries(input_str)
    self.assertEqual(result, ['A'])

    input_str = '(((A))())()()(((())))'
    result = parser.get_sub_queries(input_str)
    self.assertEqual(result, ['A'])

    with self.assertRaises(Exception):
      parser.get_sub_queries('(')

    with self.assertRaises(Exception):
      parser.get_sub_queries(')')

    with self.assertRaises(Exception):
      parser.get_sub_queries(')(')

    with self.assertRaises(Exception):
      parser.get_sub_queries('())')

    with self.assertRaises(Exception):
      parser.get_sub_queries('))))((())())')

  def test_replace_parens(self):
    input_str = '0123(())89(()()())'
    result = parser.replace_parens(input_str)
    self.assertEqual(result, '0123^^^^89^^^^^^^^')

    input_str = '0()3()6'
    result = parser.replace_parens(input_str)
    self.assertEqual(result, '0^^3^^6')

    input_str = '((A B) OR C) D OR E F (G (H OR K))'
    result = parser.replace_parens(input_str)
    self.assertEqual(result, '^^^^^^^^^^^^ D OR E F ^^^^^^^^^^^^')

  def test_split_OR_queries(self):
    input_str = '((A B) OR C) D OR E F (G (H OR K))'
    result = parser.split_OR_queries(input_str)
    self.assertEqual(result, ['((A B) OR C) D', 'E F (G (H OR K))'])

    input_str = '() OR ABC (DEF) OR G'
    result = parser.split_OR_queries(input_str)
    self.assertEqual(result, ['()', 'ABC (DEF)', 'G'])

    input_str = '(()) asdf ()()()'
    result = parser.split_OR_queries(input_str)
    self.assertEqual(result, ['(()) asdf ()()()'])

    input_str = 'hello world'
    result = parser.split_OR_queries(input_str)
    self.assertEqual(result, ['hello world'])

  def test_get_parens_segments(self):
    input_str = '01 23 (()) 89 ( () () () )'
    result = parser.get_parens_segments(input_str)
    self.assertEqual(result, ['()', '() () ()'])

    input_str = 'no parenthesis here'
    result = parser.get_parens_segments(input_str)
    self.assertEqual(result, [])

    input_str = '()'
    result = parser.get_parens_segments(input_str)
    self.assertEqual(result, [''])

    input_str = '(A)'
    result = parser.get_parens_segments(input_str)
    self.assertEqual(result, ['A'])

  def test_get_nonparens_segments(self):
    input_str = 'A ()'
    result = parser.get_nonparens_segments(input_str)
    self.assertEqual(result, ['A'])

    input_str = 'A () B C D ()'
    result = parser.get_nonparens_segments(input_str)
    self.assertEqual(result, ['A', 'B C D'])

    input_str = '() A (f(o)o(b(a)r)) B () () '
    result = parser.get_nonparens_segments(input_str)
    self.assertEqual(result, ['A', 'B'])

    input_str = '01 23 (()) 89 ( () () () )'
    result = parser.get_nonparens_segments(input_str)
    self.assertEqual(result, ['01 23', '89'])

  def test__MultiplySubqueries(self):
    input_a = ['A']
    input_b = ['B']
    result = parser._MultiplySubqueries(input_a, input_b)
    self.assertEqual(result, ['A B'])

    input_a = ['A', 'B']
    input_b = ['C']
    result = parser._MultiplySubqueries(input_a, input_b)
    self.assertEqual(result, ['A C', 'B C'])

  def test_get_AND_queries(self):
    input_str = 'A'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(result, ['A'])

    input_str = 'A OR B'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(result, ['A OR B'])

    input_str = 'A B C D E F G H'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(result, ['A B C D E F G H'])

    input_str = 'A (B C)'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(result, ['A B C'])

    input_str = 'A B (C OR D) (E OR F) (G H)'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(
        result, ['A B C E G H', 'A B C F G H', 'A B D E G H', 'A B D F G H'])

    input_str = '(((A B) C) D) E'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(result, ['E D C A B'])

    input_str = '(((A) B) C) (X Y Z)'
    result = parser.get_AND_queries(input_str)
    self.assertEqual(result, ['C B A X Y Z'])

  def test_get_OR_queries(self):
    input_str = 'A'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A'])

    input_str = 'A OR B'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A', 'B'])

    input_str = 'A OR B C'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A', 'B C'])

    input_str = 'A B OR C'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A B', 'C'])

    input_str = ' A B  OR C'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A B', 'C'])

    input_str = 'A OR B (C)'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A', 'B C'])

    input_str = '(A OR B) (C OR D)'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A C', 'A D', 'B C', 'B D'])

    input_str = 'A B OR C (D OR F)'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A B', 'C D', 'C F'])

    input_str = '(A OR B) C (D F) HELLO (WORLD)'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['C HELLO A D F WORLD', 'C HELLO B D F WORLD'])

    input_str = '0123 (()) 89 (()()())'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['0123 89'])

    input_str = '((A B) OR C) D OR E F (G (H OR K))'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['D A B', 'D C', 'E F G H', 'E F G K'])

    input_str = '(A (B (C) OR D) OR E) OR F (G OR H)'
    result = parser.get_OR_queries(input_str)
    self.assertEqual(result, ['A B C', 'A D', 'E', 'F G', 'F H'])
