"""Compose a markdown file reporting the results of the experiments.

This script looks at all the experiment files in the directory given as the
first argument.

The report is then saved in the path specified as second argument, or output to
stdout otherwise.
"""
import glob
import json
import os
import sys
import textwrap

SWARM_HOST = 'https://chromium-swarm.appspot.com'


def generate_report(data_path):
  report_lines = []
  data_path = data_path or os.path.dirname(__file__)

  # Conclusion will map each experiment to a dict that will map the datapoint
  # (labeled as 'findit_stable' or 'findit_culprit') to  a string describing
  # whether the experiment found it to be stable or flaky.
  conclusion = {}
  for data_file in glob.glob(os.path.join(data_path, 'experiment-*.json')):
    data = json.load(open(data_file))
    # Derive the test name from the gtest_filter.
    data['test_name'] = [
        x.split('=')[1]
        for x in data['additional_args_template'].split()
        if x.startswith('--gtest_filter=')
    ][0]
    data['extra_args'] = (
        data['additional_args_template'] % data['repeats_per_task'])
    report_lines.append(
        textwrap.dedent("""
        ### Analysis for flake on [{master_name}/{builder_name}/{build_number}]
         (https://findit-for-me.appspot.com/waterfall/flake?key={analysis_key})

        Test name: ```{test_name}```

        Dimensions: ```{dimensions}```

        Extra args: ```{extra_args}```
        """).format(**data))
    conclusion[data_file] = {'findit_stable': '', 'findit_culprit': ''}
    for row in data['rows']:
      row['stable'] = 'stable' if row['expected_stable'] else 'flaky'
      report_lines.append(
          textwrap.dedent("""
          #### Isolated hash:{isolate_hash}

          - Findit thought this revision was *{stable}*
          """).format(**row))
      results = row['results']
      results[
          'total_failures'] = results['total_tries'] - results['total_passes']
      flake_bots = sorted(results.get('not_all_pass_bots', []))
      stable_bots = sorted(results.get('all_pass_bots', []))
      conclusion[data_file]['findit_stable' if row['expected_stable'] else
                            'findit_culprit'] = ('experiment_stable'
                                                 if not flake_bots else
                                                 'experiment_flaky')
      # It is unreadable to list all bots used to run the experiments' tasks,
      # just list the first and last (lexicographically) in the set.
      flake_bot_summary = '...'.join(
          [flake_bots[0],
           flake_bots[-1]]) if len(flake_bots) > 1 else flake_bots
      stable_bot_summary = '...'.join(
          [stable_bots[0],
           stable_bots[-1]]) if len(stable_bots) > 1 else stable_bots
      fail_example = ''
      pass_example = ''
      # Link to example passing and failing tasks.
      if flake_bots:
        for task, task_result in row['task_results'].iteritems():
          if task_result.get('failures'):
            fail_example = '[%s](%s/task?id=%s)' % (task, SWARM_HOST, task)
      if stable_bots:
        for task, task_result in row['task_results'].iteritems():
          if task_result.get('passes'):
            pass_example = '[%s](%s/task?id=%s)' % (task, SWARM_HOST, task)

      results['flake_bots'] = flake_bot_summary
      results['stable_bots'] = stable_bot_summary
      results['pass_example'] = pass_example
      results['fail_example'] = fail_example
      report_lines.append(
          textwrap.dedent("""
          - Out of {total_tries}:
            - {total_passes} passed
              - Bots: {stable_bots}
              - Example: {pass_example}
            - {total_failures} failed
              - Bots: {flake_bots}
              - Example: {fail_example}
          """).format(**results))

  tally_lines = []
  tally = {}
  tally_lines.append('')
  tally_lines.append('| Experiment | Result |')
  tally_lines.append('| ---------- | ------ |')
  for k, v in conclusion.iteritems():
    if v['findit_stable'] == 'experiment_stable':
      if v['findit_culprit'] == 'experiment_flaky':
        v['result'] = 'CONFIRMED'  # Separate tasks agree with findit.
      else:
        v['result'] = 'BATCH REPRO'  # Separate tasks won't increase accuracy.
    else:
      if v['findit_culprit'] == 'experiment_flaky':
        v['result'] = 'NON BATCH REPRO'  # Separate tasks will increase accuracy
      else:
        v['result'] = 'WTF'  # Watch this finding.
    tally_lines.append('| %s | %s |' % (k, v['result']))
    tally.setdefault(v['result'], 0)
    tally[v['result']] += 1

  for label in ['NON BATCH REPRO', 'BATCH REPRO', 'CONFIRMED']:
    tally.setdefault(label, 0)

  tally_lines.append('')
  tally_lines.append('| Result | Tally |')
  tally_lines.append('| ------ | ----- |')
  for k, v in tally.iteritems():
    tally_lines.append('| %s | %d |' % (k, v))

  abstract_lines = []
  abstract_lines.append(
      textwrap.dedent("""
      ## Summary

      In {NON BATCH REPRO} of the cases, running separate tasks reproduced the
      flakiness in both the point considered stable and the point considered
      flaky by findit. That is, the flakiness is more easily observable by
      launching separate jobs where each executes on test run. Classified below
      as 'NON BATCH REPRO'

      In  {BATCH REPRO} of the cases, running separate tasks failed to reproduce
      flakiness on both the stable and flaky revision (as labeled by findit).
      That is, the flakiness is observable when running the tests several times
      in the same job, but not when running it in separate jobs. Labeled as
      'BATCH REPRO'

      In {CONFIRMED} of the cases, the separate tasks performed similarly to
      Findit, and would have arrived at the same conclusion. Labeled as
      'CONFIRMED'. These are perhaps true positives.""").format(**tally))

  return '\n'.join(abstract_lines + tally_lines + report_lines)


def main():
  data_path = sys.argv[1] if len(sys.argv) > 1 else None
  report = generate_report(data_path)
  if len(sys.argv) == 3:
    open(sys.argv[2], 'w').write(report)
  else:
    print report
  return 0


if __name__ == '__main__':
  sys.exit(main())
