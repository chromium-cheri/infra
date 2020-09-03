
import attr

from PB.recipes.infra.fake_flutter import Inputs

PROPERTIES = Inputs

DEPS = [
  "recipe_engine/buildbucket",
  "recipe_engine/file",
  "recipe_engine/futures",
  "recipe_engine/isolated",
  "recipe_engine/json",
  "recipe_engine/path",
  "recipe_engine/properties",
  "recipe_engine/step",
  "recipe_engine/swarming",
  "recipe_engine/url",
]


def RunSteps(api, inputs):
  config = readConfig(api, inputs.config_location)

  # let's pretend that the config has information on how to check out the repo
  # on disk.
  checkout_location = checkoutRepo(api, config)

  tests_to_run = doBuild(api, checkout_location, config)

  running_tests = []
  for test in tests_to_run:
    # spawning futures creates a greenlet for each of these. They run
    # concurrently and swap to another available greenlet while they're running
    # a step.
    running_tests.append(api.futures.spawn_immediate(runTest, api, test))

  for result in api.futures.wait(running_tests):
    result.result()  #make sure it didn't raise an exception


def readConfig(api, place):
  # Read a config thing from a place
  # This could be done in a variety of ways (local checkout, whatever), but for
  # now I'll read it via a random place on github via RPC.
  input_commit = api.buildbucket.build.input.gitiles_commit

  # I'm keeping to gitiles, since that's what LUCI supports natively.
  # Do adaptation for github as you like.
  config_url = "https://%s/%s/+/%s/%s" % (
    input_commit.host,
    input_commit.project,
    input_commit.id,
    place,
  )

  # probably you'd want this to be JSONPB at least, but we're keeping it casual
  # for this example. The "recipe_engine/proto" module has decode for this
  # purpose.

  raw_config = api.url.get_text(config_url, step_name='load config')

  return api.json.loads(raw_config.output.decode('base64'))


def checkoutRepo(api, config):
  # implement.
  #
  # This will likely be a bot_update
  # invocation (interacts with git cache, knows how to clean up crap from failed
  # checkouts, etc.)
  #
  # returns the location of the checkout
  return api.path['cache'].join('builder', 'checkout')


@attr.s
class simplisticJob(object):
  name = attr.ib()       # test name

  cmd = attr.ib()        # list of strings

  cmdname = attr.ib()    # file to write
  cmddata = attr.ib()    # data to write in file

  dims = attr.ib()       # swarming dimensions


def doBuild(api, checkout_location, config):
  # implement.
  #
  # This will hopefully call a script in checkout_location as instructed by
  # config which does all the heavy lifting (so that way your actual build
  # process, and any dependencies it may have, are encoded in your repo).
  #
  # We'll have this return a list of "simplisticJobs" which will just echo
  # a line on their respective platform.
  #
  # We'll issue swarming tasks to echo each of these.
  #
  # Note that if you want multiple 'layers' of this build tree, you probably
  # want the intermediate layers to be buildbucket builds (so they could run
  # a second layer of recipes with all the requisite functionality).
  #
  # The APIs would be different, but conceptually it's still trigger+wait in
  # this level of the tree.
  #
  # Note that these dimensions are horribly underspecified.
  return [
    simplisticJob(
        'wintest',
        ['cmd.exe', 'job.bat'], 'job.bat', 'echo winhi\r\n', {'os': 'Windows'}),
    simplisticJob(
        'lintest',
        ['bash', 'job.sh'], 'job.sh', 'echo linhi', {'os': 'Linux'})
  ]


def runTest(api, test):
  with api.step.nest("run test %s" % test.name):
    assert isinstance(test, simplisticJob)
    # first isolate the script to run. We're doing this explicitly here, but
    # I would strongly recommend that your build step prepares 'isolatable'
    # directories which are consumed here.
    iso_root = api.path.mkdtemp()
    api.file.write_raw('write test script', iso_root.join(test.cmdname), test.cmddata)
    iso = api.isolated.isolated(iso_root)
    iso.add_dir(iso_root)  # the whole thing
    iso_hash = iso.archive("isolate")

    sw_request = (
      api.swarming.task_request().
      with_name(test.name).
      #probably want a service account and lots of other stuff
      with_resultdb()
    )
    sw_request = sw_request.with_slice(0, (
      sw_request[0].
      with_command(test.cmd).
      with_isolated(iso_hash).
      with_dimensions(**test.dims).
      with_dimensions(pool='flutter.ci')
    ))

    task = api.swarming.trigger('launch', [sw_request])
    api.swarming.collect('wait', task)


def GenTests(api):
  yield api.test(
      'basic',
      api.properties(Inputs( config_location="some/path.json")),
      api.buildbucket.ci_build(),
      api.url.text('load config', api.json.dumps({
        'something': 'here',
      }).encode('base64'))
  )
