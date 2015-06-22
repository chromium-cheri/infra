#!/usr/bin/env python
import os
import sys
import re
import subprocess


def pandoc_rst_to_md(rst):
  args = [
      'pandoc',
      '-f', 'rst',
      '-t', 'markdown_strict',
  ]
  pandoc = subprocess.Popen(
      args, stdin=subprocess.PIPE, stdout=subprocess.PIPE)
  md, stderr = pandoc.communicate(rst)
  if stderr:
    print stderr
    os.exit(1)
  return md


def rst_to_md(rst):
  rst = re.sub(':doc:`([^`]+)`', r'[\1](\1.md)', rst)
  md = pandoc_rst_to_md(rst)

  def convert_header(m):
    prefix = '#' if m.group(2)[0] == '=' else '##'
    return '%s %s' % (prefix, m.group(1))
  md = re.sub(r'^(.+)\n([\-=]{2,})', convert_header, md, flags=re.M)
  md = re.sub(r'^-  ', '* ', md, flags=re.M)
  return md


def convert(rst_path, md_path):
  with open(rst_path, 'r') as f:
    rst = f.read()

  md = rst_to_md(rst)

  with open(md_path, 'w') as f:
    f.write(md)


def main():
  for rst_path in sys.argv[1:]:
    if not rst_path.endswith('.rst'):
      print 'Not an rst:', rst_path
      return 1

  for rst_path in sys.argv[1:]:
    print '%s...' % rst_path
    md_path = '%s.md' % os.path.splitext(rst_path)[0]
    convert(rst_path, md_path)
    print
  return 0


if __name__ == '__main__':
  sys.exit(main())
