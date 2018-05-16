from collections import defaultdict
from collections import Counter 

import csv
import logging
import numpy as np
import math
import MySQLdb
import re
import sys
import time


def jaccard(s1, s2):
    set_1, set_2 = set(shingles(s1)), set(shingles(s2))

    n = len(set_1.intersection(set_2))
    denom = float(len(set_1) + len(set_2) - n)
    if denom == 0:
      return 0
    return n / denom

N_GRAM = 3

# Shingles are built from crcs of trigrams.
def shingles(s):
  tokens = s.lower().split(' ')
  if len(tokens) < N_GRAM - 1:
    return []
  ret = set()

  for i in range(0, len(tokens) - (N_GRAM-1)):
    shingle = ' '.join(tokens[i:i+N_GRAM])
    ret.add(shingle)

  return ret

WORD = re.compile(r'\w+')

def vectorize(s):
 words = WORD.findall(s)
 return Counter(words)

# Maps terms to a measure of how unique they are in the corpus.
g_idf = defaultdict(lambda: 0)
N_DOCS = 1000

def build_idf():
  if len(g_idf) > 0:
    return g_idf
  for t in doc_freq:
    c = doc_freq[t]
    try:
      g_idf[t] = 1 + math.log(float(N_DOCS)/float(c))
    except Exception as e:
      print(e)
      print('%d, %d' % (N_DOCS, c))

  return g_idf

def tfidf_vectorize(s):
  idf = build_idf()
  words = WORD.findall(s)
  freqs = Counter(words)
  v = []
  for t in idf.keys():
    tf = freqs[t]
    if tf > 0:
      tf = 1 + math.log(tf)
    v.append(tf * idf[t])
  return v

# doc_freq counts the number of documents that contain the key term.
doc_freq = defaultdict(lambda: 0)

# Attempt to down-weight for common terms by dividing by doc_freq[x]
# See https://en.wikipedia.org/wiki/Tf%E2%80%93idf
def tfidf_cosine(s1, s2):
  v1, v2 = tfidf_vectorize(s1), tfidf_vectorize(s2)
  dot_product = sum(p*q for p,q in zip(v1, v2))
  magnitude = math.sqrt(sum([val**2 for val in v1])) * math.sqrt(sum([val**2 for val in v2]))
  if not magnitude:
      return 0
  return dot_product/magnitude

def cosine(s1, s2):
  v1, v2 = vectorize(s1), vectorize(s2)
  intersection = set(v1.keys()) & set(v2.keys())

  numerator = sum([v1[x] * v2[x] for x in intersection])

  sum1 = sum([v1[x]**2 for x in v1.keys()])
  sum2 = sum([v2[x]**2 for x in v2.keys()])

  denominator = math.sqrt(sum1) * math.sqrt(sum2)

  if not denominator:
    return 0.0

  return round(numerator/float(denominator), 4)

def Exec(sql_cnxn, stmt_str, stmt_args=[]):
    """Execute a statement on the given database and return a cursor."""
    if stmt_str.startswith('INSERT') or stmt_str.startswith('REPLACE'):
      logging.info('SQL stmt_str: \n%s', stmt_str)
      logging.info('SQL stmt_args: %r', stmt_args)
    else:
      logging.info('SQL stmt: \n%s', (stmt_str % tuple(stmt_args)))

    cursor = sql_cnxn.cursor()
    cursor.execute('SET NAMES utf8mb4')
    cursor.execute(stmt_str, args=stmt_args)
    print('%d rows' % cursor.rowcount)

    return cursor

database = 'monorail'
dupes_query = "select di.id as orig, si.id as dup from IssueRelation ir join Issue di on ir.dst_issue_id = di.id join Issue si on ir.issue_id = si.id where si.project_id=16 and ir.kind = 'mergedinto' order by orig desc limit 1000;"
comment_query = "select commentcontent_id from Comment where issue_id = %d order by created asc"
issue_content_query = "select content from CommentContent cc join Comment c where cc.id = c.commentcontent_id and c.issue_id=%d and c.is_description=true order by created asc limit 1;"

def get_issue_content(issue_id, cnxn):
  curs = Exec(cnxn, issue_content_query % issue_id)
  ret = None
  for row in curs.fetchall():
    ret = row[0]
  curs.close()
  return ret

def fetch_data_sets():
  #try: 
    cnxn = MySQLdb.connect(
        host='173.194.81.40', port=3306, db=database, user='seanmccullough', passwd='test', charset='utf8')

    curs = Exec(cnxn, dupes_query)
 
    dupes = defaultdict(list)

    for res in curs.fetchall():
      dupes[res[0]].append(res[1])

    curs.close()
    issue_content = defaultdict(None)

    dupes_f = open('dupes.csv', 'w')
    dupes_csv = csv.writer(dupes_f)
    for orig_id in dupes:
      # get orig content...
      orig_content = get_issue_content(orig_id, cnxn)
      issue_content[orig_id] = orig_content.encode('utf-8')
      row = [orig_id]
      row.extend(dupes[orig_id])
      dupes_csv.writerow(row)

      for dup_id in dupes[orig_id]:
        # get dupe content...
        dup_content = get_issue_content(dup_id, cnxn)
        if dup_content is not None:
          issue_content[dup_id] = dup_content.encode('utf-8') 

    dupes_f.close()

    content_f = open('content.csv', 'w')
    content_csv = csv.writer(content_f)

    for issue_id in issue_content:
      row = [issue_id, issue_content[issue_id]]
      content_csv.writerow(row)
    content_f.close()

  #except Exception as e:
  #  print('error: %s' % e)

def print_hist(bins, values):
  for i in range(len(bins)-1):
    b = bins[i]
    v = values[i]
    print('%f, %f' % (b, v))

def analyze_data():
    dupes_f = open('dupes.csv', 'r')
    dupes_csv = csv.reader(dupes_f)
    dupes = defaultdict(list)
    for row in dupes_csv:
      dupes[row[0]] = row[1:]
    dupes_f.close()

    content_f = open('content.csv', 'r')
    content_csv = csv.reader(content_f)

    issue_content = defaultdict(None)
    for row in content_csv:
      issue_content[row[0]] = row[1]
      words = set(WORD.findall(row[1]))
      for w in words:
        doc_freq[w] += 1

    content_f.close()

    dupe_count_hist = defaultdict(lambda: 0)

    jaccards, cosines, tfidf_cosines = [], [], []
    for orig_id in dupes:
      orig_content = issue_content[orig_id]
      dupe_count_hist[len(dupes[orig_id])] += 1

      for dup_id in dupes[orig_id]:
        if not dup_id in issue_content:
          continue
        dup_content = issue_content[dup_id]
        j = jaccard(orig_content, dup_content)
        cs = cosine(orig_content, dup_content)
        tfidfcs = tfidf_cosine(orig_content, dup_content)
        jaccards.append(j)
        cosines.append(cs)
        tfidf_cosines.append(tfidfcs)

    for c in dupe_count_hist:
      print('%d, %d' % (c, dupe_count_hist[c]))

    jhist, jbins = np.histogram(jaccards)
    cshist, csbins = np.histogram(cosines)
    tfidfcshist, tfidfcsbins = np.histogram(tfidf_cosines)
    print('jaccard histogram:')
    print_hist(jbins, jhist)

    print('cosine histogram:')
    print_hist(csbins, cshist)

    print('tfidf cosine histogram:')
    print_hist(tfidfcsbins, tfidfcshist)


def main():
  #fetch_data_sets()
  analyze_data()

if __name__ == '__main__':
  main()
