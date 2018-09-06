import json
import sys

from scipy import stats


def main():
  assert len(sys.argv) == 3, 'Expected two file paths as arguments'
  sample_a = json.load(open(sys.argv[1]))
  sample_b = json.load(open(sys.argv[2]))
  # Maps an isolate_hash to a contingency table like:
  # [[passes_a, fails_a], [passes_b, fails_b]]
  contingencies = {}
  for row in sample_a['rows']:
    isolate = row['isolate_hash']
    contingencies.setdefault(isolate, [[], []])
    passes = row['results']['total_passes']
    fails = row['results']['total_tries'] - passes
    contingencies[isolate][0] = [passes, fails]

  for row in sample_b['rows']:
    isolate = row['isolate_hash']
    contingencies.setdefault(isolate, [[], []])
    passes = row['results']['total_passes']
    fails = row['results']['total_tries'] - passes
    contingencies[isolate][1] = [passes, fails]

  for isolate, table in contingencies.iteritems():
    if all(table):
      print isolate, table, stats.fisher_exact(table)


if __name__ == '__main__':
  sys.exit(main())
