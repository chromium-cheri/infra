# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

import attr

from .. import cqdepend


def strip_description(description):
  return '\n'.join(l.strip() for l in description.splitlines())


COMMON_DOMAIN = '.example.com'
DEFAULT_HOST = 'x-review' + COMMON_DOMAIN
SAME_HOST = DEFAULT_HOST
Y_HOST = 'y-review' + COMMON_DOMAIN


class CQDependParsing(unittest.TestCase):

  @staticmethod
  def gen_cl(description, host=SAME_HOST):
    return cqdepend.CL(host=host, number=100, description=description)

  def parse(self, description, host=SAME_HOST):
    return cqdepend.parse_cq_depend(self.gen_cl(description, host))

  def test_basic(self):
    self.assertEqual(self.parse('Title\n\nCq-Depend: 123'), [
      cqdepend.CL(host=SAME_HOST, number=123),
    ])
    self.assertEqual(
        self.parse('Title\n\nCq-Depend: y:123', SAME_HOST),
        [cqdepend.CL(host=Y_HOST, number=123)])

  def test_multiple_values(self):
    self.assertEqual(self.parse('Title\n\nCq-Depend: 123,456'), [
      cqdepend.CL(host=SAME_HOST, number=123),
      cqdepend.CL(host=SAME_HOST, number=456),
    ])
    self.assertEqual(self.parse('Title\n\nCq-Depend: 123,y:456'), [
      cqdepend.CL(host=SAME_HOST, number=123),
      cqdepend.CL(host=Y_HOST, number=456),
    ])

  def test_not_last_paragraph(self):
    self.assertEqual(self.parse('Cq-Depends: not-footer:123'), [])
    self.assertEqual(self.parse(strip_description('''
      Title

      Cq-Depend: valid-but-not-a-footer:123
      Because not the paragraph.

      Change-id: deadbeef
    ''')), [])

  def test_trivial_none_found(self):
    self.assertEqual(self.parse('Title'), [])
    self.assertEqual(self.parse('Title\n\nFooter: value'), [])

  def test_invalid_are_ignored(self):
    self.assertEqual(self.parse(strip_description('''
      Title

      Cq-Depend: bad value
      Cq-Depend: 123
      Cq-Depend: bad,bad:not-number,y:456,what?
    ''')), [
      cqdepend.CL(host=SAME_HOST, number=123),
      cqdepend.CL(host=Y_HOST, number=456),
    ])

  def test_case_incensitive(self):
    self.assertEqual(self.parse('Title\n\ncQ-DePeNd: Y:456'), [
      cqdepend.CL(host=Y_HOST, number=456),
    ])

  def test_space_incensitive(self):
    self.assertEqual(self.parse('Title\n\nCQ-Depend:  y:456 , 123 '), [
      cqdepend.CL(host=SAME_HOST, number=123),
      cqdepend.CL(host=Y_HOST, number=456),
    ])

  def test_no_space_around_colon(self):
    self.assertEqual(self.parse('Title\n\nCQ-Depend:  y: 456'), [])

  def test_no_review_suffix(self):
    self.assertEqual(self.parse('Title\n\nCQ-Depend: y-review:456'), [])

  def test_dups(self):
    self.assertEqual(self.parse('Title\n\nCq-Depend: 123,123'), [
      cqdepend.CL(host=SAME_HOST, number=123),
    ])


class CQDependLinting(unittest.TestCase):
  @staticmethod
  def without_message(*lint_messages):
    return [attr.evolve(lm, message=None) for lm in lint_messages]

  def test_all_clear(self):
    self.assertEqual(cqdepend.lint_cq_depend('All\n\nCq-Depend: 123'), [])

  def test_warn(self):
    lms = cqdepend.lint_cq_depend('Cq-Depend: 1')
    self.assertEqual(self.without_message(*lms), [
      cqdepend.LintMessage(
          lineno=1, badtext='Cq-Depend: 1', level='WARNING', message=None)
    ])
    self.assertIn('must be in the last paragraph', lms[0].message)

    lms = cqdepend.lint_cq_depend('Cq-Depend: 1\n\nChange-Id: Ideadbeef')
    self.assertEqual(self.without_message(*lms), [
      cqdepend.LintMessage(
          lineno=1, badtext='Cq-Depend: 1', level='WARNING', message=None)
    ])

    lms = cqdepend.lint_cq_depend('T\n\nCq-Depend: 1\n\nChange-Id: Ideadbeef')
    self.assertEqual(self.without_message(*lms), [
      cqdepend.LintMessage(
          lineno=3, badtext='Cq-Depend: 1', level='WARNING', message=None)
    ])

  def test_error(self):
    lms = cqdepend.lint_cq_depend('T\n\nCq-Depend: 1,?:2,c-review:3,d:4')
    self.assertEqual(self.without_message(*lms), [
      cqdepend.LintMessage(
          lineno=3, badtext='?:2', level='ERROR', message=None),
      cqdepend.LintMessage(
          lineno=3, badtext='c-review:3', level='ERROR', message=None),
    ])
    self.assertIn('invalid format', lms[0].message)
    self.assertIn('must not include -review', lms[1].message)


def numbers_of(cls):
  return [cl.number for cl in cls]


class CLTest(unittest.TestCase):
  def test_flatten_transitive_deps_basic(self):
    cls = [cqdepend.CL(host=DEFAULT_HOST, number=i, deps=[]) for i in xrange(4)]
    # 0 -> 1, 2
    # 1 -> 2, 3
    cls[0].deps.extend((cls[1], cls[2]))
    cls[1].deps.extend((cls[2], cls[3]))

    deps = cls[0].flatten_transitive_deps()
    self.assertEqual(numbers_of(deps), [1, 2, 3])

    deps = cls[1].flatten_transitive_deps()
    self.assertEqual(numbers_of(deps), [2, 3])

  def test_flatten_transitive_cycle(self):
    cls = [cqdepend.CL(host=DEFAULT_HOST, number=i, deps=[]) for i in xrange(3)]
    # 0 -> 1
    # 1 -> 0, 2
    cls[0].deps.append(cls[1])
    cls[1].deps.extend((cls[0], cls[2]))

    deps = cls[0].flatten_transitive_deps()
    self.assertEqual(numbers_of(deps), [1, 2])

    deps = cls[1].flatten_transitive_deps()
    self.assertEqual(numbers_of(deps), [0, 2])

    deps = cls[2].flatten_transitive_deps()
    self.assertEqual(numbers_of(deps), [])

  def test_flatten_transitive_outofscope(self):
    cl1 = cqdepend.CL(host=DEFAULT_HOST, number=1, deps=[])
    cl2 = cqdepend.CL(host=DEFAULT_HOST, number=2, deps=[])
    cl3 = cqdepend.CL(host=DEFAULT_HOST, number=3, outofscope=True, deps=None)
    cl4 = cqdepend.CL(host=DEFAULT_HOST, number=4, deps=[])
    # 1 -> 2 -> (3 outofscope)
    #       \-> 4
    cl1.deps.extend([cl2, cl3])
    cl2.deps.extend([cl3, cl4])
    self.assertEqual(cl1.flatten_transitive_deps(), [cl2, cl3, cl4])
    self.assertEqual(cl3.flatten_transitive_deps(), [])


def fake_gerrit_accessor(related=None, details=None):
  class Gerrit(cqdepend.GerritAccessor):
    def get_related(_self, cl):
      assert cl.host and cl.number and cl.revision, cl
      return related[cl]
    def get_change_details(_self, cl):
      assert cl.host and cl.number, cl
      return details[cl]
  return Gerrit()


def resp_rel(num, ps=1, rev=None, parents=None, status='NEW'):
  rev = rev or 'rev-%d-%d' % (num, ps)
  if parents is None:
    parents = ['rev-%d-1' % (num-1)]
  return {
    '_change_number': num,
    'project': 'prj',
    'status': status,
    'commit' : {
      'commit': rev,
      'parents': [
        {'commit': p}
        for p in parents
      ],
    },
  }


def resp_info(num, ps=1, rev=None, msg=None, status='NEW'):
  rev =  rev or 'rev-%d-%d' % (num, ps)
  if msg is None:
    msg = 'Description\n\nNum-Ps: %d-%d\nRev: %s' % (num, ps, rev)
  return {
    '_number': num,
    'project': 'prj',
    'branch': 'master',
    'current_revision': rev,
    'revisions': {
      rev: {
        'commit': {
          'message': msg,
        },
        '_number': ps,
      },
    },
    'status': status,
  }


def bare(num, host=DEFAULT_HOST):
  return cqdepend.CL(host=host, number=num)


def detailed(num, host=DEFAULT_HOST, **kw):
  return cqdepend._cl_from_change_info(host, resp_info(num, **kw))


class TestDependenciesProcessing(unittest.TestCase):

  def test_related_from_gerrit_response(self):
    resp = resp_rel(num=5, rev='deadbeef', parents=['a', 'b'], status='MERGED')
    r = cqdepend._Related.from_related_info(resp)
    self.assertEqual(r, cqdepend._Related(
        number=5,
        revision='deadbeef',
        parents=('a', 'b'),
        project='prj',
        status='MERGED',
    ))

  def test_cl_from_detailed_info_response(self):
    cl = cqdepend._cl_from_change_info(DEFAULT_HOST, resp_info(5, 3))
    self.assertEqual(cl, cqdepend.CL(
      host=DEFAULT_HOST,
      number=5,
      patchset=3,
      revision='rev-5-3',
      description='Description\n\nNum-Ps: 5-3\nRev: rev-5-3',
      status='NEW',
      project='prj',
      target_ref='refs/heads/master',
      deps=[],
      must_submit_after=[],
    ))

    cl = bare(1)

  def test_git_no_deps(self):
    cl = detailed(1)
    g = fake_gerrit_accessor(related={cl: {'changes': []}})
    self.assertEqual(cqdepend._get_git_based_deps(cl, g), ([], []))

  def test_git_simple(self):
    cl3, cl4, cl5 = [detailed(i, rev='rev-%d' % i) for i in [3, 4, 5]]
    related = {
      # Gerrit may return the same related list for each right after pushing 3
      # CLs at once, but as changes are made to CLs in chain independently
      # (e.g., editing patchset) related response may start to vary.
      cl: {
        'changes': [
          resp_rel(3, rev='rev-3', parents=['rev-something']),
          resp_rel(4, rev='rev-4', parents=['rev-3']),
          resp_rel(5, rev='rev-5', parents=['rev-4', 'rev-100']),
        ],
      } for cl in [cl3, cl4, cl5]
    }
    g = fake_gerrit_accessor(related=related)

    self.assertEqual(cqdepend._get_git_based_deps(cl3, g), ([], []))
    self.assertEqual(cqdepend._get_git_based_deps(cl4, g),
                     ([bare(3)], [bare(3)]))
    self.assertEqual(cqdepend._get_git_based_deps(cl5, g),
                     ([bare(4), bare(3)], [bare(4)]))

  def test_git_complex(self):
    # These are already merged to master.
    # |    |
    # 1 -> 2 -> 13, 17 -> 29 -> 37 -> 45.
    #           |   |
    #           These are on the same level, because 29 has two parents.
    related = {'changes': [
      resp_rel(37, rev='rev-37', parents=['rev-29']),
      resp_rel(13, rev='rev-13', parents=['master_tip']),
      resp_rel(17, rev='rev-17', parents=['merged_in_master', 'rev-13']),
      resp_rel(29, rev='rev-29', parents=['rev-13', 'rev-17']),
      resp_rel(45, rev='rev-45', parents=['rev-37']),
      resp_rel(2, rev='master_tip', parents=['master_subtip'], status='MERGED'),
      resp_rel(1, rev='master_subtip', parents=['orphan'], status='MERGED'),
    ]}

    cl37 = detailed(37, rev='rev-37')
    cl29 = detailed(29, rev='rev-29')
    g = fake_gerrit_accessor(related={cl37: related, cl29: related})

    deps, parents = cqdepend._get_git_based_deps(cl37, g)
    self.assertEqual(numbers_of(deps), [29, 13, 17, 2, 1])
    self.assertEqual(numbers_of(parents), [29])

    deps, parents = cqdepend._get_git_based_deps(cl29, g)
    self.assertEqual(numbers_of(deps), [13, 17, 2, 1])
    self.assertEqual(numbers_of(parents), [13, 17])

  def test_dependencies_none(self):
    g = fake_gerrit_accessor(
        details={bare(1): resp_info(1)},
        related={detailed(1): {'changes': []}})
    cl = cqdepend.compute_dependencies(bare(1), g)
    # There aren't any deps.
    self.assertEqual(cl.deps, [])
    self.assertEqual(cl.must_submit_after, [])

  def test_dependencies_only_git(self):
    # Simulate chain of 5 CLs, first one of which has been merged,
    # and third abandoned.
    same_for_73_and_74 = {'changes': [
      resp_rel(71, ps=1, parents=['long-ago-merged'], status='MERGED'),
      resp_rel(72, ps=1, parents=['rev-71-1']),
      resp_rel(73, ps=1, parents=['rev-72-1'], status='ABANDONED'),
      resp_rel(74, ps=1, parents=['rev-73-1']),
      resp_rel(75, ps=1, parents=['rev-74-1']),
    ]}
    g = fake_gerrit_accessor(
        related={
          detailed(74, ps=1): same_for_73_and_74,
          detailed(73, ps=1, status='ABANDONED'): same_for_73_and_74,
          # Simulate CL 72 being rebased on top of the latest master tip after
          # CL 73 and 74 have been uploaded.
          detailed(72, ps=2): {'changes': [
            resp_rel(72, ps=2, parents=['tip']),
            resp_rel(73, ps=1, parents=['rev-72-1'], status='ABANDONED'),
            resp_rel(74, ps=1, parents=['rev-73-1']),
            resp_rel(75, ps=1, parents=['rev-74-1']),
          ]},
          # No related CLs check for 71 because it has been merged.
        },
        details={
          bare(74): resp_info(74, ps=1),
          bare(73): resp_info(73, ps=1, status='ABANDONED'),
          bare(72): resp_info(72, ps=2),
          bare(71): resp_info(71, ps=2, status='MERGED'),
        }
    )
    cl74 = cqdepend.compute_dependencies(bare(74), g)
    self.assertEqual(numbers_of(cl74.deps), [71, 72, 73])
    self.assertEqual(numbers_of(cl74.must_submit_after), [73])

    cl71, cl72, cl73 = cl74.deps
    self.assertEqual(cl73.deps, [cl71, cl72])
    self.assertEqual(numbers_of(cl73.must_submit_after), [72])
    # However, cl72 due to rebase, won't have 71 as a dependency.
    self.assertEqual(cl72.deps, [])
    self.assertEqual(cl72.must_submit_after, [])

  def test_dependencies_only_cqdep_chain(self):
    msg73 = 'T\n\nCQ-Depend: y:88'
    msg88 = 'T\n\nCQ-Depend: 89'
    g = fake_gerrit_accessor(
        related={
          detailed(73, msg=msg73):              {'changes': []},
          # 88 is merged, no check for related changes.
          detailed(89, ps=3, host=Y_HOST):      {'changes': []},
        },
        details={
          bare(73):              resp_info(73, msg=msg73),
          bare(88, host=Y_HOST): resp_info(88, msg=msg88, status='MERGED'),
          bare(89, host=Y_HOST): resp_info(89, ps=3),
        }
    )
    cl73 = cqdepend.compute_dependencies(bare(73), g)
    self.assertEqual(numbers_of(cl73.deps), [88])
    cl88 = cl73.deps[0]
    self.assertEqual(numbers_of(cl88.deps), [89])
    cl89 = cl88.deps[0]

    self.assertEqual(cl73.must_submit_after, [])

    self.assertEqual(cl73.flatten_transitive_deps(), [cl88, cl89])
    self.assertEqual(cl88.host, Y_HOST)
    self.assertEqual(cl89, detailed(89, ps=3, host=Y_HOST))

  def test_dependencies_only_cqdep_diamond(self):
    msg88 = 'T\n\nCQ-Depend: 76, 77'
    msg7x = 'T\n\nCQ-Depend: 66'
    g = fake_gerrit_accessor(
        related={
          detailed(88, msg=msg88): {'changes': []},
          detailed(77, msg=msg7x): {'changes': []},
          detailed(76, msg=msg7x): {'changes': []},
          detailed(66): {'changes': []},
        },
        details={
          bare(88): resp_info(88, msg=msg88),
          bare(77): resp_info(77, msg=msg7x),
          bare(76): resp_info(76, msg=msg7x),
          bare(66): resp_info(66),
        }
    )
    cl88 = cqdepend.compute_dependencies(bare(88), g)
    self.assertEqual(numbers_of(cl88.deps), [76, 77])
    self.assertEqual(sorted(numbers_of(cl88.flatten_transitive_deps())),
                     [66, 76, 77])
    self.assertEqual(cl88.must_submit_after, [])  # CQ-Depend ones don't count.

  def test_dependencies_only_cqdep_cycle(self):
    msg73 = 'T\n\nCQ-Depend: 74'
    msg74 = 'T\n\nCQ-Depend: 73'
    g = fake_gerrit_accessor(
        related={
          detailed(73, msg=msg73): {'changes': []},
          detailed(74, msg=msg74): {'changes': []},
        },
        details={
          bare(73): resp_info(73, msg=msg73),
          bare(74): resp_info(74, msg=msg74),
        }
    )
    cl73 = cqdepend.compute_dependencies(bare(73), g)
    self.assertEqual(numbers_of(cl73.deps), [74])
    cl74 = cl73.deps[0]
    self.assertEqual(cl74.deps, [cl73])

  def test_dependencies_same(self):
    """Tests CQ-Depend duplicating Git child(73) -> parent(72) relationship."""
    msg73 = 'T\n\nCQ-Depend: 72'
    git72_73 = map(resp_rel, [72, 73])
    g = fake_gerrit_accessor(
        related={
          detailed(72):            {'changes': git72_73},
          detailed(73, msg=msg73): {'changes': git72_73},
        },
        details={
          bare(72): resp_info(72),
          bare(73): resp_info(73, msg=msg73),
        }
    )
    cl73 = cqdepend.compute_dependencies(bare(73), g)
    self.assertEqual(cl73.deps, [detailed(72)])
    self.assertEqual(numbers_of(cl73.must_submit_after), [72])

  def test_dependencies_complex(self):
    # Simulates the following state in Gerrit:
    #
    #  x72 <- x73  <-----   x74  <- x75
    #          ^             ^      ^
    #          |             |      |
    #          v             |      |
    #         y85 <- y86 <- y87     |
    #                  \            |
    #                   ------>-----/
    msg73 = 'T\n\nCQ-Depend: y:85'
    msg85 = 'T\n\nCQ-Depend: x:73'
    msg86 = 'T\n\nCQ-Depend: x:75'
    msg87 = 'T\n\nCQ-Depend: x:74'
    git7x = map(resp_rel, [72, 73, 74, 75])
    git8y = map(resp_rel, [85, 86, 87])
    g = fake_gerrit_accessor(
        related={
          detailed(72):            {'changes': git7x},
          detailed(73, msg=msg73): {'changes': git7x},
          detailed(74):            {'changes': git7x},
          detailed(75):            {'changes': git7x},

          detailed(85, host=Y_HOST, msg=msg85): {'changes': git8y},
          detailed(86, host=Y_HOST, msg=msg86): {'changes': git8y},
          detailed(87, host=Y_HOST, msg=msg87): {'changes': git8y},
        },
        details={
          bare(72): resp_info(72),
          bare(73): resp_info(73, msg=msg73),
          bare(74): resp_info(74),
          bare(75): resp_info(75),

          bare(85, host=Y_HOST): resp_info(85, msg=msg85),
          bare(86, host=Y_HOST): resp_info(86, msg=msg86),
          bare(87, host=Y_HOST): resp_info(87, msg=msg87),
        }
    )

    def sorted_tdeps(num, host=DEFAULT_HOST):
      cl = cqdepend.compute_dependencies(bare(num, host=host), g)
      return sorted(numbers_of(cl.flatten_transitive_deps()))

    self.assertEqual(sorted_tdeps(72), [])
    self.assertEqual(sorted_tdeps(73), [72, 85])
    self.assertEqual(sorted_tdeps(74), [72, 73, 85])
    self.assertEqual(sorted_tdeps(75), [72, 73, 74, 85])

    self.assertEqual(sorted_tdeps(85, Y_HOST), [72, 73])
    self.assertEqual(sorted_tdeps(86, Y_HOST), [72, 73, 74, 75, 85])
    self.assertEqual(sorted_tdeps(87, Y_HOST), [72, 73, 74, 75, 85, 86])

  def test_dependencies_outofscope(self):
    msg73 = 'T\n\nCQ-Depend: y:88'
    g = fake_gerrit_accessor(
        related={
          detailed(73, msg=msg73): {'changes': []},
        },
        details={
          bare(73): resp_info(73, msg=msg73),
          bare(88, Y_HOST): cqdepend.GerritAccessor.OUTOFSCOPE,
        }
    )
    cl73 = cqdepend.compute_dependencies(bare(73), g)
    self.assertEqual(numbers_of(cl73.deps), [88])
    cl88 = cl73.deps[0]
    self.assertTrue(cl88.outofscope)
    self.assertIsNone(cl88.deps)

  def test_dependencies_outofscope_starting_cl(self):
    g = fake_gerrit_accessor(
        details={bare(88): cqdepend.GerritAccessor.OUTOFSCOPE})
    cl88 = cqdepend.compute_dependencies(bare(88), g)
    self.assertTrue(cl88.outofscope)
    self.assertIsNone(cl88.deps)

  def test_git_deps_diamond_diff_revisions_of_same_change(self):
    # Actually happened, see https://crbug.com/988309.
    # 444 has 2 parents, which are diff revisions of the same change 333.
    related = {"changes": [
			{
				"status": "NEW",
				"_revision_number": 1,
				"project": "project",
				"_current_revision_number": 1,
				"_change_number": 444,
				"commit": {
					"commit": "444-rev-1",
					"parents": [
						{ "commit": "333-rev-11" },
						{ "commit": "333-rev-12" }
					],
				}
			},
			{
				"status": "NEW",
				"_revision_number": 12,
				"project": "project",
				"_current_revision_number": 12,
				"_change_number": 333,
				"commit": {
					"commit": "333-rev-12",
					"parents": [
						{ "commit": "222-rev-1" }
					],
				}
			},
			{
				"status": "NEW",
				"_revision_number": 11,
				"project": "project",
				"_current_revision_number": 12,
				"_change_number": 333,
				"commit": {
					"commit": "333-rev-11",
					"parents": [
						{ "commit": "long-ago-merged-parent-of-333-rev-11" }
					],
				}
			},
			{
				"status": "NEW",
				"_revision_number": 1,
				"project": "project",
				"_current_revision_number": 1,
				"_change_number": 222,
				"commit": {
					"commit": "222-rev-1",
					"parents": [
						{ "commit": "long-ago-merged-parent-of-222-rev-1" }
					],
				}
			},
		]}
    cl = cqdepend.CL('example.com', 444,
                     revision='83768788af4fd090aeb1fc48a09f8158fdca8d15')
    g = fake_gerrit_accessor(related={cl: related})
    deps, parents = cqdepend._get_git_based_deps(cl, g)
    self.assertEqual(numbers_of(deps), [333, 222])
    self.assertEqual(numbers_of(parents), [333])
