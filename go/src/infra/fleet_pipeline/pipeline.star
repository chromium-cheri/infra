load("@stdlib//internal/graph.star", "graph")
# load("/proto.star", "pipeline_config_pb")

pipeline_root = "pipeline_root"
root_key = graph.key(pipeline_root, "...")

def _generate(ctx):
    for n in graph.children(root_key):
        ctx.output["pipeline-%s.cfg" % n.props.name] = json.indent(json.encode(n.props.cfg))

    # ctx.output["test.cfg"] = proto.to_jsonpdb(p)
    # ctx.output["test.textpb"] = proto.to_textpb(p)

def _new(name = "", owners = None, description = "", definition = None, trigger = None):
    d = {
        "definition": definition,
        "name": name,
        "description": description,
        "owner": owners or [],
    }
    d.update(trigger or {})

    # No op if already set
    graph.add_node(root_key, idempotent = True)

    graph.add_node(
        graph.key(pipeline_root, name),
        props = {"name": name, "cfg": d},
    )
    graph.add_edge(root_key, graph.key(pipeline_root, name))

def _definition(fetch, transformers = None, drivers = None):
    return {"from": fetch, "transformers": transformers, "drivers": drivers}

def _fetch(source, select = None, where = None):
    d = {"select": select, "where": where}
    d.update(source)
    return d

def _dimensions(**dims):
    return {"simple": dims}

def _swarming(server):
    return {"swarming": {"server": server}}

def _fetchfile(path = "", content = "", content_type = ""):
    if path != "" and content != "":
        fail("cannot specify both path and content for a file")
    d = {"content_type": content_type}
    if path != "":
        d["path"] = path
    else:
        d["content"] = content
    return {"file": d}

def _cron(schedule):
    return {"cron_schedule": schedule}

pipeline = struct(
    new = _new,
    definition = _definition,
)

def _ufs_fetcher(
        prod = True,
        namespace = "os",
        ufs_resource = "",
        fields = None):
    if not fields:
        fail("Fields must be specified as a list")

    d = {
        "instance": {
            "dev": not prod,
            "namespace": namespace,
        },
        "ufs_resource": ufs_resource,
        "fields": fields,
    }

    return {"ufs": d}

source = struct(
    fetch = _fetch,
    swarming = _swarming,
    fetchfile = _fetchfile,
    dimensions = _dimensions,
    ufs = _ufs_fetcher,
)

def _if_true(oldField, newField = "", then_ = None, else_ = None, keepOld = False):
    d = {
        "newField": newField,
        "when": [
            {
                "sourceField": oldField,
                "eqBool": True,
                "resultStr": then_,
            },
        ],
        "keepOld": keepOld,
    }
    if else_:
        d["elseStr"] = else_
    return {"case": d}

def _join(how = "INNER", right = None, left_key = "", right_key = ""):
    return {"join": {
        "type": how,
        "right": right,
        "left_key": left_key,
        "right_key": right_key,
    }}

transformer = struct(
    join = _join,
    if_true = _if_true,
)

def _ufs_driver(
        prod = True,
        namespace = "os",
        ufs_resource = "",
        resource_key = "",
        attribute_map = None):
    d = {
        "instance": {
            "dev": not prod,
            "namespace": namespace,
        },
        "ufs_resource": ufs_resource,
        "resource_key": resource_key,
        "attribute_map": attribute_map,
    }

    return {"ufs": d}

def _file(path, template = ""):
    return {"file": {"path": path, "template": template}}

driver = struct(
    ufs = _ufs_driver,
    file = _file,
)

trigger = struct(
    cron = _cron,
)
lucicfg.generator(impl = _generate)
