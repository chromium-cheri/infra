import re


# Parse output of "ninja -t graph"

NODE_LABEL_RE = re.compile('^"([^"]+)" \[label="([^"]*)"\]$')
SIMPLE_EDGE_RE = re.compile('^"([^"]+)" -> "([^"]+)" \[label=" ([^"]*)"\]$')
COMPLEX_EDGE_RE = re.compile('^"([^"]+)" \[label="([^"]*)", shape=ellipse\]$')
COMPLEX_EDGE_OUTPUT_RE = re.compile('^"([^"]+)" -> "([^"]+)"$')
COMPLEX_EDGE_INPUT_RE = re.compile(
    '^"([^"]+)" -> "([^"]+)" \[arrowhead=none(?: style=(dotted))?\]$')

class Node(object):
  def __init__(self):
    self.in_edge_id = None
    self.out_edge_ids = []

class Edge(object):
  def __init__(self, rule_name):
    self.rule_name = rule_name
    self.input_ids = []  # Direct inputs + implicit inputs.
    self.order_only_input_ids = []
    self.output_ids = []


class Graph(object):
  def __init__(self):
    self.id_to_node_label = {}
    self.label_to_node_id = {}
    self.id_to_edge = {}
    self.id_to_node = {}

    self.processors = [
        (NODE_LABEL_RE, self.OnNode),
        (SIMPLE_EDGE_RE, self.OnSimpleEdge),
        (COMPLEX_EDGE_RE, self.OnComplexEdge),
        (COMPLEX_EDGE_OUTPUT_RE, self.OnComplexEdgeOutput),
        (COMPLEX_EDGE_INPUT_RE, self.OnComplexEdgeInput),
    ]

  def AddNodeIfNotExist(self, node_id):
    if node_id not in self.id_to_node:
      self.id_to_node[node_id] = Node()
    return self.id_to_node[node_id]

  def OnNode(self, node_id, label):
    assert label not in self.label_to_node_id
    assert node_id not in self.id_to_node_label
    self.label_to_node_id[label] = node_id
    self.id_to_node_label[node_id] = label
    self.AddNodeIfNotExist(node_id)

  def OnSimpleEdge(self, input_node_id, output_node_id, edge_rule_name):
    edge = Edge(edge_rule_name)
    edge_id = id(edge)
    self.id_to_edge[edge_id] = edge
    input_node = self.AddNodeIfNotExist(input_node_id)
    output_node = self.AddNodeIfNotExist(output_node_id)
    input_node.out_edge_ids.append(edge_id)
    assert output_node.in_edge_id is None
    output_node.in_edge_id = edge_id
    edge.input_ids.append(input_node_id)
    edge.output_ids.append(output_node_id)

  def OnComplexEdge(self, edge_id, edge_rule_name):
    edge = Edge(edge_rule_name)
    self.id_to_edge[edge_id] = edge

  def OnComplexEdgeOutput(self, edge_id, output_node_id):
    assert edge_id in self.id_to_edge
    edge = self.id_to_edge[edge_id]
    output_node = self.AddNodeIfNotExist(output_node_id)
    edge.output_ids.append(output_node_id)
    assert output_node.in_edge_id is None
    output_node.in_edge_id = edge_id

  def OnComplexEdgeInput(self, input_node_id, edge_id, dotted):
    order_only = dotted is not None
    assert edge_id in self.id_to_edge
    edge = self.id_to_edge[edge_id]
    input_node = self.AddNodeIfNotExist(input_node_id)
    if order_only:
      edge.order_only_input_ids.append(input_node_id)
    else:
      edge.input_ids.append(input_node_id)
    input_node.out_edge_ids.append(edge_id)

  def GetInputsFor(self, node_label):
    if node_label not in self.label_to_node_id:
      return []

    node_id = self.label_to_node_id[node_label]
    node_ids = [node_id]
    input_labels = []
    while node_ids:
      node_id = node_ids.pop()
      node = self.id_to_node[node_id]
      if node.in_edge_id is None:
        input_labels.append(self.id_to_node_label[node_id])
      else:
        in_edge = self.id_to_edge[node.in_edge_id]
        node_ids.extend(in_edge.input_ids)
    return input_labels

  @classmethod
  def Load(cls, path):
    with open(path, 'rb') as f:
      lines = f.readlines()

    graph = cls()
    for line in lines:
      for regex, processor_func in graph.processors:
        match = regex.match(line)
        if match:
          processor_func(*match.groups())
          break
      else:
        line = line.strip()
        if line not in ['digraph ninja {', 'rankdir="LR"', 'edge [fontsize=10]',
                        'node [fontsize=10, shape=box, height=0.25]', '}']:
          print 'Unknown line: %s' % line
    return graph


# Parse output of "ninja -t deps"

DEPS_TARGET_RE = re.compile('(\S+): #deps (\d+), deps mtime \d+ \((\w+)\)$')

class Target(object):
  def __init__(self, valid):
    self.valid = valid
    self.deps = []

def LoadDeps(path):
  deps = {}
  with open(path, 'rb') as f:
    lines = f.readlines()

  index = 0
  total_lines = len(lines)
  while index < total_lines:
    line = lines[index].strip()
    index += 1
    if not line:
      continue

    match = DEPS_TARGET_RE.match(line)
    if match:
      target_label, deps_number, state = match.groups()
      target = Target(state == 'VALID')
      deps_number = int(deps_number)
      assert index + deps_number < total_lines, target_label
      target.deps = [dep.strip() for dep in lines[index:index + deps_number]]
      index += deps_number + 1
      deps[target_label] = target
    else:
      print 'Unknown line: %s' % line

  return deps

import time

start_time = time.time()

# TODO: verify that ninja could get the dependency info even if a cxx/cc fails.
f1 = 'graph.txt'
f2 = 'fail_graph.txt'
graph = Graph.Load(f1)

f1 = 'deps.txt'
f2 = 'fail_deps.txt'
deps = LoadDeps(f1)

target_label = 'obj/third_party/WebKit/Source/core/frame/frame/DOMTimerCoordinator.o'
target_deps = deps[target_label].deps

full_deps = []
for dep in target_deps:
  if dep.startswith('gen/'):
    full_deps.extend(graph.GetInputsFor(dep))
  else:
    full_deps.append(dep)

full_deps = map(lambda x: x.lstrip('./'), full_deps)

import urllib2
import json

# https://luci-milo.appspot.com/buildbot/chromium.webkit/WebKit%20Mac%20Builder/194977
bad_rev = '1b901526d84b86839e58b340a117eef6b40a7706'
good_rev = '549cad5d1141989cc3cac9ae7161984b40ae5607'
# https://luci-milo.appspot.com/buildbot/chromium.linux/Linux%20Builder/78846
#bad_rev = '505735cda080442c7d251abc0dcf4601d7b041a7'
#good_rev = 'c9b712c8235af3f64fdcc84cf5a4ddbf34eb20aa'

# Find culprit based on deps.
url = 'https://chromium.googlesource.com/chromium/src/+log/%s..%s?format=json&name-status=1' % (
    good_rev, bad_rev)
commits = json.loads(urllib2.urlopen(url).read()[len(')]}\'\n'):])['log']

culprits = {}

for commit in commits:
  matched_files = []
  for file_diff in commit['tree_diff']:
    if file_diff['type'] in ['modify', 'add', 'copy', 'rename']:
      if file_diff['new_path'] in full_deps:
        matched_files.append(file_diff['new_path'])
    if file_diff['type'] in ['rename', 'delete']:
      if file_diff['old_path'] in full_deps:
        matched_files.append(file_diff['old_path'])
  if matched_files:
    culprits[commit['commit']] = matched_files

end_time = time.time()
print 'Took %f' % (end_time - start_time)
print json.dumps(culprits, indent=2)
