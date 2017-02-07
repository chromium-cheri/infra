#!/usr/bin/env python
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import ast
import collections
import itertools
import json
import logging
import os
import subprocess
import sys
import tempfile

from contextlib import contextmanager
from cStringIO import StringIO as StringIO

### Exported stuff ###

class Var(object):
  """Var must be used in the rules file to declare known variables.

  Example:
    asset_color = Var(str, "the color theme of asset files to download")

  Var takes two arguments, a 'var_type' and 'help_text'. Both are mandatory.
    * var_type may be one of (str, int, bool)
    * help_text should be a short string literal explaining what this variable
      is used for.
  """
  def __init__(self, var_type, help_text):
    self.var_type = var_type
    self.help_text = help_text


@contextmanager
def Subdir(_path):
  """Subdir is used to set the subdirectory of the bindeps folder you want
  the following packages to be installed in.

  Example:
    with Subdir("node_js"):
      Depend("node/core", "version:6.3.4")
      Depend("chromium/node/dependency", "deadbeef...deadbeef")

  Would install the 'node/core' and 'chromium/node/dependency' packages in the
  'node_js' subdirectory of the bindeps folder.

  Subdir statements MAY NOT be nested.
  """
  yield


def Depend(_package_pattern, _version):
  """Depend declares a single package dependency. It's sensitive to the current
  Subdir value.

  The package_pattern may have the following wildcards which will be filled in
  with the appropriate values on the host machine:
    * ${platform} -- (e.g. 'windows', 'mac', 'linux')
    * ${arch}     -- (e.g. 'amd64', etc.)
  """
  pass


def Error(_fmtStr, *_args):
  """Causes the entire bindeps script to stop and emit the given error."""
  pass

def HostPlatform():
  return ""

def HostArch():
  return ""

### Implementation stuff ###

class parsedModule(object):
  def __init__(self, filename):
    self.filename = filename
    with open(filename) as f:
      body = f.read()
    self.lines = body.splitlines()
    tree = ast.parse(body)
    self.must_be(tree, ast.Module)
    self.tree = tree

  @staticmethod
  def expand(node):
    return [getattr(node, attr) for attr in node._fields]

  def err(self, node, msg):
    if node and 'lineno' in node._attributes:
      logging.error("On %s:%d", self.filename, node.lineno)
      logging.error("  %s", self.lines[node.lineno-1])
      if 'col_offset' in node._attributes:
        logging.error("  "+("~"*node.col_offset)+"^")
    else:
      logging.error("In %s", self.filename)
    logging.error(msg)
    raise ValueError()

  def must(self, node, attr, value):
    actual = getattr(node, attr)
    if actual != value:
      self.err(
        node,
        "%s.%s == %r (should be %r)" % (
          node.__class__.__name__, attr, actual, value))

  def must_be(self, node, astType):
    if not isinstance(node, astType):
      self.err(node, "unexpected node %r, wanted %r" % (
        node.__class__.__name__, astType.__name__))


class varDecl(collections.namedtuple('varDecl', 'type help')):
  VALID_TYPES = {'int': int, 'str': str, 'bool': bool}


class RulesFile(object):
  EXPRESSION_WHITELIST = {
    ast.BoolOp, ast.Or, ast.Compare, ast.And, ast.Name, ast.Eq, ast.Str,
    ast.In, ast.Tuple,

    ast.Load   # this is an internal detail of python's ast library.
  }

  def __init__(self, filepath, tree, var_decls):
    self.filepath = filepath
    self.tree = tree
    self.var_decls = var_decls

  @classmethod
  def parse_import(cls, mod, node):
    """This looks for a statement like:

      from bindeps import X, Y, Z

    where X, Y, and Z are exported symbols from this file.
    """
    _, aliases, _ = mod.expand(node)
    mod.must(node, 'module', 'bindeps')
    mod.must(node, 'level', 0)

    allowed_imports = set(x for x in dir(sys.modules[__name__]) if
                          x[0].isupper())
    for alias in aliases:
      name, _ = mod.expand(alias)
      mod.must(alias, 'asname', None)
      if name not in allowed_imports:
        mod.err(node, "Disallowed import symbol %r" % name)

  @classmethod
  def parse_call(cls, mod, node):
    mod.must_be(node, ast.Call)
    mod.must_be(node.func, ast.Name)
    if len(node.keywords) != 0:
      mod.err(node, "unexpected keyword args")

    return node.func.id, node.args

  @classmethod
  def check_call(cls, mod, node, name, num_args):
    actual_name, args = cls.parse_call(mod, node)
    if actual_name != name:
      mod.err(node, "unexpected function name %s (expected %s)" %
              (actual_name, name))

    if num_args < 0:
      if len(args) < -num_args:
        mod.err(node, "expected at least %d positional arguments" % -num_args)
    else:
      if len(args) != num_args:
        mod.err(node, "expected exactly %d positional arguments" % num_args)
    return args

  @classmethod
  def parse_var(cls, mod, node):
    arg0, arg1 = cls.check_call(mod, node, 'Var', 2)

    # arg 0 is a type
    mod.must_be(arg0, ast.Name)
    if arg0.id not in varDecl.VALID_TYPES:
      mod.err(node, "unsupported Var type %r" % arg0.id)
    var_type = varDecl.VALID_TYPES[arg0.id]

    # arg 1 is a help-string
    mod.must_be(arg1, ast.Str)
    return varDecl(var_type, arg1.s)

  @classmethod
  def parse_depend(cls, mod, expr):
    pkg, vers = cls.check_call(mod, expr.value, 'Depend', 2)
    mod.must_be(pkg, ast.Str)
    mod.must_be(vers, ast.Str)

  @classmethod
  def parse_error(cls, mod, expr):
    args = cls.check_call(mod, expr.value, 'Error', -1)
    mod.must_be(args[0], ast.Str)

  @classmethod
  def parse_expression(cls, mod, node):
    for n in ast.walk(node):
      # it might be a call to HostPlatform or HostArch
      if isinstance(n, ast.Call):
        name, args = cls.parse_call(mod, n)
        if name not in ('HostArch', 'HostPlatform'):
          mod.err(n, "unknown function call in expression")
        if len(args) != 0:
          mod.err(n, "bad call")

      elif n.__class__ not in cls.EXPRESSION_WHITELIST:
        mod.err(n, "unexpected node in expression: %s" % n.__class__)

  @classmethod
  def parse_condition(cls, mod, node):
    mod.must_be(node, ast.If)
    cls.parse_expression(mod, node.test)
    for stmt in itertools.chain(node.body, node.orelse):
      if isinstance(stmt, ast.Assign):
        targets, value = mod.expand(stmt)
        if len(targets) != 1:
          mod.err(stmt, "Expected exactly 1 assignment target")
        mod.must_be(targets[0], ast.Name)
        cls.parse_expression(mod, value)

      elif isinstance(stmt, ast.With):
        cls.parse_subdir(mod, stmt)

      elif isinstance(stmt, ast.Expr):
        f = stmt.value
        mod.must_be(f, ast.Call)
        mod.must_be(f.func, ast.Name)
        if f.func.id == 'Error':
          cls.parse_error(mod, stmt)
        else:
          cls.parse_depend(mod, stmt)

      elif isinstance(stmt, ast.If):
        cls.parse_condition(mod, stmt)

      else:
        mod.err(stmt, "unknown statement: %s" % stmt.__class__.__name__)

  @classmethod
  def parse_subdir(cls, mod, node):
    mod.must_be(node.context_expr, ast.Call)
    mod.must(node, 'optional_vars', None)
    subdir_path, = cls.check_call(mod, node.context_expr, 'Subdir', 1)
    mod.must_be(subdir_path, ast.Str)
    for stmt in node.body:
      cls.parse_depend(mod, stmt)

  @classmethod
  def parse(cls, filepath):
    mod = parsedModule(filepath)

    had_import = False
    remove_lines = []
    var_decls = {}
    saw_assignment = False

    for i, stmt in enumerate(mod.tree.body):
      if isinstance(stmt, ast.ImportFrom):
        if had_import:
          mod.err(stmt, "Expected exactly 1 import statement")
        had_import = True
        remove_lines.append(i)
        cls.parse_import(mod, stmt)

      elif isinstance(stmt, ast.Assign):
        targets, value = mod.expand(stmt)
        if len(targets) != 1:
          mod.err(stmt, "Expected exactly 1 assignment target")
        mod.must_be(targets[0], ast.Name)

        if isinstance(value, ast.Call):
          if saw_assignment:
            mod.err(stmt, (
              "All Var declarations must occur before any local "
              "variable assignments."))
          var_decls[targets[0].id] = cls.parse_var(mod, value)
          remove_lines.append(i)
        else:
          saw_assignment = True
          cls.parse_expression(mod, value)

      elif isinstance(stmt, ast.If):
        cls.parse_condition(mod, stmt)

      elif isinstance(stmt, ast.Expr):
        cls.parse_depend(mod, stmt)

      elif isinstance(stmt, ast.With):
        cls.parse_subdir(mod, stmt)

      else:
        mod.err(stmt, "unknown statement: %s" % stmt.__class__.__name__)

    if not had_import:
      mod.err(None, "Expected exactly 1 import statement")
    for i in reversed(remove_lines):
      mod.tree.body.pop(i)

    return cls(filepath, mod, var_decls)


def list_vars(rules):
  for name, decl in rules.var_decls.iteritems():
    print "%s (%s) - %s" % (name, decl.type.__name__, decl.help)
  return 0


def render_rules(rules, var_data):
  had_errors = False
  env = {}
  for name, decl in rules.var_decls.iteritems():
    if name not in var_data:
      had_errors = True
      logging.error("missing required value for Var %r (%s) -- %s" %
                    (name, decl.type.__name__, decl.help))
    else:
      provided_val = var_data[name]
      if isinstance(provided_val, unicode):
        provided_val = provided_val.encode('utf-8')
      if not isinstance(provided_val, decl.type):
        logging.error("wrong type for Var %r: got %s (expected %s) -- %s" %
                      (name, type(provided_val).__name__, decl.type.__name__,
                       decl.help))
      else:
        env[name] = provided_val
  if had_errors:
    sys.exit(1)

  outFile = StringIO()
  code = compile(rules.tree.tree, rules.filepath, 'exec')
  # Var() lines have already been removed from the tree, no need to implement
  # it.
  env['HostArch'] = HostArch
  env['HostPlatform'] = HostPlatform

  curSubdirRef = [""]
  lastPrintedSubdirRef = [""]
  @contextmanager
  def subdirImpl(path):
    if path == lastPrintedSubdirRef[0]:
      yield
    else:
      curSubdirRef[0] = path
      yield
      curSubdirRef[0] = ""
  env['Subdir'] = subdirImpl

  def dependImpl(pkg, vers):
    if curSubdirRef[0] != lastPrintedSubdirRef[0]:
      print >>outFile, "\n@Subdir %s" % curSubdirRef[0]
      lastPrintedSubdirRef[0] = curSubdirRef[0]
    print >> outFile, "%s %s" % (pkg, vers)
  env['Depend'] = dependImpl

  hadErrorsRef = [False]
  def errorImpl(msg, *args):
    hadErrorsRef[0] = True
    logging.error(msg % args)
  env['Error'] = errorImpl

  exec(code, env)

  if hadErrorsRef[0]:
    raise ValueError()

  return outFile.getvalue()


SCRIPT_DIR = os.path.dirname(os.path.realpath(__file__))
LOGGER = logging.getLogger(__name__)

def parse_opts(args):
  ap = argparse.ArgumentParser()
  ap.add_argument('--rules', help="The path to the rulefile.",
                  default=os.path.join(SCRIPT_DIR, 'rules.bindeps'))
  ap.add_argument('--verbose', help="Make lots of noise.", action='store_true')

  def vars_arg(parser):
    parser.add_argument(
      '--vars', help="The path to the input variables (as JSON).",
      required=True)

  sub = ap.add_subparsers(dest="mode")

  # list-vars
  sub.add_parser('list-vars', help="Print the expected variables.")

  # print
  print_cmd = sub.add_parser('print', help="Print the derived ensure file.")
  vars_arg(print_cmd)

  # ensure
  ensure_cmd = sub.add_parser(
    'ensure',
    help="Invoke `cipd` to actually ensure the result of the rule file.",
  )
  vars_arg(ensure_cmd)
  ensure_cmd.add_argument('--root', help="The path to the `cipd` root",
                          default=SCRIPT_DIR)
  ensure_cmd.add_argument('--service-url', help="The url of the cipd service",
                          default="https://chrome-infra-packages.appspot.com")

  opts = ap.parse_args(args)

  opts.rules = os.path.abspath(opts.rules)
  if hasattr(opts, 'vars'):
    opts.vars = os.path.abspath(opts.vars)
  if hasattr(opts, 'root'):
    opts.root = os.path.abspath(opts.root)

  return opts



def main(args):
  opts = parse_opts(args)

  logging.basicConfig()
  LOGGER.setLevel(logging.DEBUG if opts.verbose else logging.INFO)

  try:
    rules = RulesFile.parse(opts.rules)
  except ValueError:
    sys.exit(1)

  if opts.mode == 'list-vars':
    return list_vars(rules)

  elif opts.mode in ('print', 'ensure'):
    with open(opts.vars) as f:
      var_data = json.load(f)
    try:
      rendered = render_rules(rules, var_data)
    except ValueError:
      sys.exit(1)

    if opts.mode == 'print':
      sys.stdout.write(rendered)
      return 0

    else:
      p = subprocess.Popen([
        'cipd', 'ensure',
        '-ensure-file', '-',
        '-root', opts.root,
        '-service-url', opts.service_url,
      ], stdin=subprocess.PIPE)
      p.communicate(rendered)
      if p.returncode != 0:
        print
        print "Fetching binary dependencies failed."
        print
        print "It's possible that you need to authenticate in order to access"
        print "the cipd server. Your current account information is:"
        info = "UNKNOWN"
        try:
          info = subprocess.check_output(['cipd', 'auth-info']).splitlines()[0]
        except subprocess.CalledProcessError:
          pass
        print "    ", info
        print
        print "You can log into an account using `cipd auth-login`."
        print
        print "Check the cipd log above for more detailed errors."
      return p.returncode

  else:
    logging.error("unknown mode %r", opts.mode)
    return 1


if __name__ == '__main__':
   sys.exit(main(sys.argv[1:]))
