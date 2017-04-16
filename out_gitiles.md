# Package documentation for [recipe\_engine](https://github.com/luci/recipes-py)
## Table of Contents

**Recipe Modules**
  * [generator_script](#recipe_modules-generator_script)
  * [json](#recipe_modules-json) &mdash; Methods for producing and consuming JSON.
  * [path](#recipe_modules-path)
  * [platform](#recipe_modules-platform)
  * [properties](#recipe_modules-properties)
  * [python](#recipe_modules-python)
  * [raw_io](#recipe_modules-raw_io)
  * [shutil](#recipe_modules-shutil)
  * [step](#recipe_modules-step)
  * [tempfile](#recipe_modules-tempfile)
  * [time](#recipe_modules-time)
  * [uuid](#recipe_modules-uuid)

**Recipes**
  * [engine_tests/bad_subprocess](#recipes-engine_tests_bad_subprocess) &mdash; Tests that daemons that hang on to STDOUT can't cause the engine to hang.
  * [engine_tests/depend_on/bad_properties](#recipes-engine_tests_depend_on_bad_properties)
  * [engine_tests/depend_on/bottom](#recipes-engine_tests_depend_on_bottom)
  * [engine_tests/depend_on/dont_need_properties](#recipes-engine_tests_depend_on_dont_need_properties)
  * [engine_tests/depend_on/dont_need_properties_helper](#recipes-engine_tests_depend_on_dont_need_properties_helper)
  * [engine_tests/depend_on/need_return_schema](#recipes-engine_tests_depend_on_need_return_schema)
  * [engine_tests/depend_on/need_return_schema_helper](#recipes-engine_tests_depend_on_need_return_schema_helper)
  * [engine_tests/depend_on/no_return](#recipes-engine_tests_depend_on_no_return)
  * [engine_tests/depend_on/top](#recipes-engine_tests_depend_on_top)
  * [engine_tests/expect_exception](#recipes-engine_tests_expect_exception) &mdash; Tests that step_data can accept multiple specs at once.
  * [engine_tests/functools_partial](#recipes-engine_tests_functools_partial) &mdash; Engine shouldn't explode when step_test_data gets functools.
  * [engine_tests/multi_test_data](#recipes-engine_tests_multi_test_data) &mdash; Tests that step_data can accept multiple specs at once.
  * [engine_tests/nonexistent_command](#recipes-engine_tests_nonexistent_command)
  * [engine_tests/recipe_paths](#recipes-engine_tests_recipe_paths) &mdash; Tests that recipes have access to names, resources and their package.
  * [engine_tests/undeclared_method](#recipes-engine_tests_undeclared_method)
  * [engine_tests/unicode](#recipes-engine_tests_unicode)
  * [engine_tests/whitelist_steps](#recipes-engine_tests_whitelist_steps) &mdash; Tests that step_data can accept multiple specs at once.
  * [generator_script:example](#recipes-generator_script_example)
  * [json:example](#recipes-json_example)
  * [path:example](#recipes-path_example)
  * [platform:example](#recipes-platform_example)
  * [properties:example](#recipes-properties_example)
  * [python:example](#recipes-python_example) &mdash; Launches the repo bundler.
  * [raw_io:example](#recipes-raw_io_example)
  * [shutil:example](#recipes-shutil_example)
  * [step:example](#recipes-step_example)
  * [step:tests/active_result](#recipes-step_tests_active_result)
  * [step:tests/defer](#recipes-step_tests_defer)
  * [step:tests/nested](#recipes-step_tests_nested)
  * [step:tests/stdio](#recipes-step_tests_stdio)
  * [step:tests/subannotations](#recipes-step_tests_subannotations)
  * [step:tests/timeout](#recipes-step_tests_timeout)
  * [step:tests/trigger](#recipes-step_tests_trigger)
  * [tempfile:example](#recipes-tempfile_example)
  * [time:example](#recipes-time_example)
  * [uuid:example](#recipes-uuid_example)
## Recipe Modules

### *recipe_modules* / [generator\_script](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script/__init__.py#L1): [recipe_engine/json](#recipe_modules-json), [recipe_engine/path](#recipe_modules-path), [recipe_engine/python](#recipe_modules-python), [recipe_engine/step](#recipe_modules-step)

#### **class [GeneratorScriptApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script/api.py/api.py#L7)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&mdash; **def [\_\_call\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script/api.py#L8)(self, path_to_script, \*args, \*\*kwargs):**

Run a script and generate the steps emitted by that script.

The script will be invoked with --output-json /path/to/file.json. The script
is expected to exit 0 and write steps into that file. Once the script
outputs all of the steps to that file, the recipe will read the steps from
that file and execute them in order. Any *args specified will be
additionally passed to the script.

The step data is formatted as a list of JSON objects. Each object
corresponds to one step, and contains the following keys:
  name: the name of this step.

  cmd: a list of strings that indicate the command to run (e.g. argv)

  env: a {key:value} dictionary of the environment variables to override.
   every value is formatted with the current environment with the python
   % operator, so a value of "%(PATH)s:/some/other/path" would resolve to
   the current PATH value, concatenated with ":/some/other/path"

  ok_ret: a list of non-error return codes. This defaults to [0]

  infra_step: a bool which indicates that failures in this step are 'infra'
    failures and should abort with a purple coloration instead red.

  step_nest_level: an integer which indicates that this step should appear
    on the build status page with this indentation level.

  always_run: a bool which indicates that this step should run, even if
    some previous step failed.

  outputs_presentation_json: a bool which indicates that this step will emit
    a presentation json file. If this is True, the cmd will be extended with
    a `--presentation-json /path/to/file.json`. This file will be used to
    update the step's presentation on the build status page. The file will
    be expected to contain a single json object, with any of the following
    keys:
      logs: {logname: [lines]} specifies one or more auxillary logs.
      links: {link_name: link_content} to add extra links to the step.
      step_summary_text: A string to set as the step summary.
      step_text: A string to set as the step text.
      properties: {prop: value} build_properties to add to the build status
        page. Note that these are write-only: The only way to read them is
        via the status page. There is intentionally no mechanism to read
        them back from inside of the recipes.

kwargs:
  env - The environment for the generated steps.
### *recipe_modules* / [json](https://github.com/luci/recipes-py/tree/master/recipe_modules/json)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/__init__.py#L5): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/python](#recipe_modules-python), [recipe_engine/raw_io](#recipe_modules-raw_io)

Methods for producing and consuming JSON.

#### **class [JsonApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py/api.py#L75)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&mdash; **def [\_\_init\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py#L76)(self, \*\*kwargs):**

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&mdash; **def [input](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py#L97)(self, data):**

A placeholder which will expand to a file path containing <data>.

&mdash; **def [is\_serializable](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py#L89)(self, obj):**

Returns True if the object is JSON-serializable.

&emsp; **@classmethod**<br>&mdash; **def [loads](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py#L85)(self, data, \*\*kwargs):**

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&mdash; **def [output](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py#L102)(self, add_json_log=True, name=None, leak_to=None):**

A placeholder which will expand to '/tmp/file'.

If leak_to is provided, it must be a Path object. This path will be used in
place of a random temporary file, and the file will not be deleted at the
end of the step.

&mdash; **def [read](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/api.py#L113)(self, name, path, add_json_log=True, output_name=None, \*\*kwargs):**

Returns a step that reads a JSON file.
### *recipe_modules* / [path](https://github.com/luci/recipes-py/tree/master/recipe_modules/path)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/__init__.py#L5): [recipe_engine/platform](#recipe_modules-platform), [recipe_engine/properties](#recipe_modules-properties)

#### **class [PathApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py/api.py#L119)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

PathApi provides common os.path functions as well as convenience functions
for generating absolute paths to things in a testable way.

It defines paths to standard directories:
- start_dir: the directory where the recipe execution starts.
- cache: a directory where each subdirectory is a cache of a specific format,
  e.g. for git, isolate, goma, etc. A program that runs the recipe has a right
  to cleanup individual subdirectories in the cache directory.
  Typical usage: api.path["cache'].join("mycache")
- tmp_base: the base directory for temporary files.

Mocks:
  exists (list): Paths which should exist in the test case. Thes must be paths
    using the [*_ROOT] placeholders. ex. '[BUILD_ROOT]/scripts'.

&mdash; **def [\_\_contains\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L282)(self, pathname):**

&mdash; **def [\_\_dir\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L308)(self):**

&mdash; **def [\_\_getattr\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L299)(self, name):**

&mdash; **def [\_\_getitem\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L294)(self, name):**

&mdash; **def [\_\_init\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L155)(self, \*\*kwargs):**

&mdash; **def [\_\_setitem\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L285)(self, pathname, path):**

&mdash; **def [abs\_to\_path](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L233)(self, abs_string_path):**

Converts an absolute path string `string_path` to a real Path object,
using the most appropriate known base path.

* abs_string_path MUST be an absolute path
* abs_string_path MUST be rooted in one of the configured base paths known
  to the path module.

This method will find the longest match in all the following:
  * module resource paths
  * recipe resource paths
  * package repo paths
  * dynamic_paths
  * base_paths

Example:
```
  # assume [START_DIR] == "/basis/dir/for/recipe"
  api.path.abs_to_path("/basis/dir/for/recipe/some/other/dir") ->
    Path("[START_DIR]/some/other/dir")
```

Raises an ValueError if the preconditions are not met, otherwise returns the
Path object.

&mdash; **def [assert\_absolute](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L213)(self, path):**

&mdash; **def [get\_config\_defaults](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L147)(self):**

&mdash; **def [initialize](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L186)(self):**

&mdash; **def [mkdtemp](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L216)(self, prefix):**

Makes a new temp directory, returns path to it.

&mdash; **def [mock\_add\_paths](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/api.py#L208)(self, path):**

For testing purposes, assert that |path| exists.
### *recipe_modules* / [platform](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform)

#### **class [PlatformApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py/api.py#L27)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

Provides host-platform-detection properties.

Mocks:
  name (str): A value equivalent to something that might be returned by
    sys.platform.
  bits (int): Either 32 or 64.

&mdash; **def [\_\_init\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L37)(self, \*\*kwargs):**

&emsp; **@property**<br>&mdash; **def [arch](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L89)(self):**

&emsp; **@property**<br>&mdash; **def [bits](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L83)(self):**

&emsp; **@property**<br>&mdash; **def [cpu\_count](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L93)(self):**

The number of CPU cores, according to multiprocessing.cpu_count().

&emsp; **@property**<br>&mdash; **def [is\_linux](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L75)(self):**

&emsp; **@property**<br>&mdash; **def [is\_mac](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L71)(self):**

&emsp; **@property**<br>&mdash; **def [is\_win](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L67)(self):**

&emsp; **@property**<br>&mdash; **def [name](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L79)(self):**

&emsp; **@staticmethod**<br>&mdash; **def [normalize\_platform\_name](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/api.py#L98)(platform):**

One of python's sys.platform values -> 'win', 'linux' or 'mac'.
### *recipe_modules* / [properties](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties)

#### **class [PropertiesApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py/api.py#L12)([RecipeApiPlain](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L693), collections.Mapping):**

Provide an immutable mapping view into the 'properties' for the current run.

The value of this api is equivalent to this transformation of the legacy
build values:
  val = factory_properties
  val.update(build_properties)

&mdash; **def [\_\_getitem\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py#L35)(self, key):**

&mdash; **def [\_\_init\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py#L24)(self, \*\*kwargs):**

&mdash; **def [\_\_iter\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py#L41)(self):**

&mdash; **def [\_\_len\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py#L38)(self):**

&mdash; **def [legacy](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py#L44)(self):**

Returns a set of properties, possibly used by legacy scripts.

&mdash; **def [thaw](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/api.py#L58)(self):**

Returns a vanilla python jsonish dictionary of properties.
### *recipe_modules* / [python](https://github.com/luci/recipes-py/tree/master/recipe_modules/python)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/__init__.py#L5): [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

#### **class [PythonApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/api.py/api.py#L9)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&mdash; **def [\_\_call\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/api.py#L10)(self, name, script, args=None, unbuffered=True, \*\*kwargs):**

Return a step to run a python script with arguments.

&mdash; **def [failing\_step](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/api.py#L63)(self, name, text, as_log=None):**

Return a failing step (correctly recognized in expectations).

&mdash; **def [inline](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/api.py#L27)(self, name, program, add_python_log=True, \*\*kwargs):**

Run an inline python program as a step.

Program is output to a temp file and run when this step executes.

&mdash; **def [result\_step](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/api.py#L44)(self, name, text, retcode, as_log=None):**

Return a no-op step that exits with a specified return code.

&mdash; **def [succeeding\_step](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/api.py#L59)(self, name, text, as_log=None):**

Return a succeeding step (correctly recognized in expectations).
### *recipe_modules* / [raw\_io](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io)

#### **class [RawIOApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/api.py/api.py#L171)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&emsp; **@staticmethod**<br>&mdash; **def [input](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/api.py#L172)(data, suffix=''):**

Returns a Placeholder for use as a step argument.

This placeholder can be used to pass data to steps. The recipe engine will
dump the 'data' into a file, and pass the filename to the command line
argument.

data MUST be of type 'str' (not basestring, not unicode).

If 'suffix' is not '', it will be used when the engine calls
tempfile.mkstemp.

See example.py for usage example.

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&emsp; **@staticmethod**<br>&mdash; **def [input\_text](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/api.py#L190)(data, suffix=''):**

Returns a Placeholder for use as a step argument.

data MUST be of type 'str' (not basestring, not unicode). The str is
expected to have valid utf-8 data in it.

Similar to input(), but ensures that 'data' is valid utf-8 text. Any
non-utf-8 characters will be replaced with �.

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&emsp; **@staticmethod**<br>&mdash; **def [output](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/api.py#L203)(suffix='', leak_to=None, name=None):**

Returns a Placeholder for use as a step argument, or for std{out,err}.

If 'leak_to' is None, the placeholder is backed by a temporary file with
a suffix 'suffix'. The file is deleted when the step finishes.

If 'leak_to' is not None, then it should be a Path and placeholder
redirects IO to a file at that path. Once step finishes, the file is
NOT deleted (i.e. it's 'leaking'). 'suffix' is ignored in that case.

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&emsp; **@staticmethod**<br>&mdash; **def [output\_dir](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/api.py#L229)(suffix='', leak_to=None, name=None):**

Returns a directory Placeholder for use as a step argument.

If 'leak_to' is None, the placeholder is backed by a temporary dir with
a suffix 'suffix'. The dir is deleted when the step finishes.

If 'leak_to' is not None, then it should be a Path and placeholder
redirects IO to a dir at that path. Once step finishes, the dir is
NOT deleted (i.e. it's 'leaking'). 'suffix' is ignored in that case.

&emsp; **@[returns\_placeholder](https://github.com/luci/recipes-py/tree/master/recipe_engine/util.py#L119)**<br>&emsp; **@staticmethod**<br>&mdash; **def [output\_text](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/api.py#L217)(suffix='', leak_to=None, name=None):**

Returns a Placeholder for use as a step argument, or for std{out,err}.

Similar to output(), but uses an OutputTextPlaceholder, which expects utf-8
encoded text.
Similar to input(), but tries to decode the resulting data as utf-8 text,
replacing any decoding errors with �.
### *recipe_modules* / [shutil](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/__init__.py#L5): [recipe_engine/json](#recipe_modules-json), [recipe_engine/path](#recipe_modules-path), [recipe_engine/python](#recipe_modules-python), [recipe_engine/raw_io](#recipe_modules-raw_io)

#### **class [ShutilApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py/api.py#L7)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&mdash; **def [copy](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L16)(self, name, source, dest, step_test_data=None, \*\*kwargs):**

Copy a file.

&mdash; **def [copytree](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L31)(self, name, source, dest, symlinks=False, \*\*kwargs):**

Run shutil.copytree in a step.

&mdash; **def [glob](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L67)(self, name, pattern, test_data=None, \*\*kwargs):**

Performs glob search on a directory.

Returns list of files found.

&mdash; **def [listdir](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L105)(self, name, path, step_test_data=None, \*\*kwargs):**

Wrapper for os.listdir.

&mdash; **def [makedirs](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L120)(self, name, path, mode=511, \*\*kwargs):**

Like os.makedirs, except that if the directory exists, then there is no
error.

&mdash; **def [read](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L45)(self, name, path, test_data=None, \*\*kwargs):**

Read a file and return its contents.

&mdash; **def [remove](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L92)(self, name, path, \*\*kwargs):**

Remove the given file.

&mdash; **def [rmtree](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L8)(self, path, \*\*kwargs):**

&mdash; **def [write](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/api.py#L53)(self, name, path, data, \*\*kwargs):**

Write the given data to a file.
### *recipe_modules* / [step](https://github.com/luci/recipes-py/tree/master/recipe_modules/step)

#### **class [StepApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py/api.py#L13)([RecipeApiPlain](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L693)):**

&emsp; **@property**<br>&mdash; **def [InfraFailure](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L37)(self):**

See recipe_api.py for docs. 

&emsp; **@property**<br>&mdash; **def [StepFailure](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L27)(self):**

See recipe_api.py for docs. 

&emsp; **@property**<br>&mdash; **def [StepTimeout](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L42)(self):**

See recipe_api.py for docs. 

&emsp; **@property**<br>&mdash; **def [StepWarning](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L32)(self):**

See recipe_api.py for docs. 

&mdash; **def [\_\_call\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L135)(self, name, cmd, ok_ret=None, infra_step=False, wrapper=(), timeout=None, allow_subannotations=None, trigger_specs=None, stdout=None, stderr=None, stdin=None, step_test_data=None):**

Returns a step dictionary which is compatible with annotator.py.

Args:
  name (string): The name of this step.
  cmd (list of strings): in the style of subprocess.Popen or None to create
    a no-op fake step.
  ok_ret (tuple or set of ints, str): allowed return codes. Any unexpected
    return codes will cause an exception to be thrown. If you pass in the
    value 'any' or 'all', the engine will allow any return code to be
    returned. Defaults to {0}
  infra_step: Whether or not this is an infrastructure step. Infrastructure
    steps will place the step in an EXCEPTION state and raise InfraFailure.
  wrapper: If supplied, a command to prepend to the executed step as a
    command wrapper.
  timeout: If supplied, the recipe engine will kill the step after the
    specified number of seconds.
  cwd (str or None): absolute path to working directory for the command
  allow_subannotations (bool): if True, lets the step emit its own
      annotations. NOTE: Enabling this can cause some buggy behavior. Please
      strongly consider using step_result.presentation instead. If you have
      questions, please contact infra-dev@chromium.org.
  trigger_specs: a list of trigger specifications
  stdout: Placeholder to put step stdout into. If used, stdout won't appear
      in annotator's stdout (and |allow_subannotations| is ignored).
  stderr: Placeholder to put step stderr into. If used, stderr won't appear
      in annotator's stderr.
  stdin: Placeholder to read step stdin from.
  step_test_data (func -> recipe_test_api.StepTestData): A factory which
      returns a StepTestData object that will be used as the default test
      data for this step. The recipe author can override/augment this object
      in the GenTests function.

Returns:
  Opaque step object produced and understood by recipe engine.

&mdash; **def [\_\_init\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L17)(self, \*\*kwargs):**

&emsp; **@property**<br>&mdash; **def [active\_result](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L47)(self):**

The currently active (open) result from the last step that was run.

Allows you to do things like:
  try:
    api.step('run test', [..., api.json.output()])
  finally:
    result = api.step.active_result
    if result.json.output:
      new_step_text = result.json.output['step_text']
      api.step.active_result.presentation.step_text = new_step_text

This will update the step_text of the test, even if the test fails. Without
this api, the above code would look like:

  try:
    result = api.step('run test', [..., api.json.output()])
  except api.StepFailure as f:
    result = f.result
    raise
  finally:
    if result.json.output:
      new_step_text = result.json.output['step_text']
      api.step.active_result.presentation.step_text = new_step_text

&mdash; **def [combine\_with\_context](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L102)(self, key, value):**

Combines |value| with the value for |key| in current context, if any.
Returns the combined value.

&emsp; **@property**<br>&mdash; **def [context](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L75)(self):**

Returns a context manager which can set values applying to all steps
within the block.

Example usage:
  with api.step.context({'cwd': api.path['checkout']}):
    api.step(...)

Valid keys:
  cwd (Path object from api.path):  working directory
  env ({name -> value}): environment variables
  infra_step (bool): whether the step failure should be marked as infra
      failure
  name (str): step name prefix
  nest_level (int): the nesting level of all steps. Use the nest() method
    instead of directly manipulating this value.

See recipe_api.py for more info.

&emsp; **@property**<br>&mdash; **def [defer\_results](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L130)(self):**

See recipe_api.py for docs. 

&mdash; **def [get\_from\_context](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L97)(self, key, default=None):**

Returns |key|'s value from context if present, otherwise |default|.

&emsp; **@contextlib.contextmanager**<br>&mdash; **def [nest](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L108)(self, name):**

Nest allows you to nest steps hierarchically on the build UI.

Calling

    with api.step.nest(<name>):
      ...

will generate a dummy step with the provided name. All other steps run
within this with statement will be hidden from the UI by default under this
dummy step in a collapsible hierarchy. Nested blocks can also nest within
each other.

The nesting is implemented by adjusting the 'name' and 'nest_level' fields
of the context (see the context() method above).

&emsp; **@recipe_api.composite_step**<br>&mdash; **def [run\_from\_dict](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/api.py#L232)(self, dct):**
### *recipe_modules* / [tempfile](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile/__init__.py#L5): [recipe_engine/path](#recipe_modules-path), [recipe_engine/shutil](#recipe_modules-shutil)

#### **class [TempfileApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile/api.py/api.py#L10)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&emsp; **@contextlib.contextmanager**<br>&mdash; **def [temp\_dir](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile/api.py#L11)(self, prefix):**
### *recipe_modules* / [time](https://github.com/luci/recipes-py/tree/master/recipe_modules/time)

#### **class [TimeApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/api.py/api.py#L10)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&mdash; **def [\_\_init\_\_](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/api.py#L11)(self, \*\*kwargs):**

&mdash; **def [time](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/api.py#L19)(self):**

Return current timestamp as a float number of seconds since epoch.

&mdash; **def [utcnow](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/api.py#L27)(self):**

Return current UTC time as a datetime.datetime.
### *recipe_modules* / [uuid](https://github.com/luci/recipes-py/tree/master/recipe_modules/uuid)

#### **class [UuidApi](https://github.com/luci/recipes-py/tree/master/recipe_modules/uuid/api.py/api.py#L9)([RecipeApi](https://github.com/luci/recipes-py/tree/master/recipe_engine/recipe_api.py#L825)):**

&mdash; **def [random](https://github.com/luci/recipes-py/tree/master/recipe_modules/uuid/api.py#L10)(self):**

Generates and returns a random UUID as a string.
## Recipes

### *recipes* / [engine\_tests/bad\_subprocess](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/bad_subprocess.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/bad_subprocess.py#L7): [recipe_engine/python](#recipe_modules-python)

Tests that daemons that hang on to STDOUT can't cause the engine to hang.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/bad_subprocess.py#L11)(api):**
### *recipes* / [engine\_tests/depend\_on/bad\_properties](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/bad_properties.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/bad_properties.py#L8): [recipe_engine/properties](#recipe_modules-properties)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/bad_properties.py#L20)(api):**
### *recipes* / [engine\_tests/depend\_on/bottom](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/bottom.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/bottom.py#L8): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/bottom.py#L22)(api, number):**
### *recipes* / [engine\_tests/depend\_on/dont\_need\_properties](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/dont_need_properties.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/dont_need_properties.py#L8): [recipe_engine/properties](#recipe_modules-properties)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/dont_need_properties.py#L14)(api):**
### *recipes* / [engine\_tests/depend\_on/dont\_need\_properties\_helper](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/dont_need_properties_helper.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/dont_need_properties_helper.py#L8): [recipe_engine/properties](#recipe_modules-properties)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/dont_need_properties_helper.py#L19)(api):**
### *recipes* / [engine\_tests/depend\_on/need\_return\_schema](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/need_return_schema.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/need_return_schema.py#L8): [recipe_engine/properties](#recipe_modules-properties)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/need_return_schema.py#L18)(api):**
### *recipes* / [engine\_tests/depend\_on/need\_return\_schema\_helper](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/need_return_schema_helper.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/need_return_schema_helper.py#L8): [recipe_engine/properties](#recipe_modules-properties)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/need_return_schema_helper.py#L16)(api):**
### *recipes* / [engine\_tests/depend\_on/no\_return](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/no_return.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/no_return.py#L8): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/no_return.py#L18)(api):**
### *recipes* / [engine\_tests/depend\_on/top](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/top.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/top.py#L8): [recipe_engine/properties](#recipe_modules-properties)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/depend_on/top.py#L22)(api, to_pass):**
### *recipes* / [engine\_tests/expect\_exception](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/expect_exception.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/expect_exception.py#L7): [recipe_engine/step](#recipe_modules-step)

Tests that step_data can accept multiple specs at once.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/expect_exception.py#L11)(api):**
### *recipes* / [engine\_tests/functools\_partial](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/functools_partial.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/functools_partial.py#L12): [recipe_engine/step](#recipe_modules-step)

Engine shouldn't explode when step_test_data gets functools.partial.

This is a regression test for a bug caused by this revision:
http://src.chromium.org/viewvc/chrome?revision=298072&view=revision

When this recipe is run (by run_test.py), the _print_step code is exercised.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/functools_partial.py#L14)(api):**
### *recipes* / [engine\_tests/multi\_test\_data](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/multi_test_data.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/multi_test_data.py#L7): [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

Tests that step_data can accept multiple specs at once.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/multi_test_data.py#L12)(api):**
### *recipes* / [engine\_tests/nonexistent\_command](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/nonexistent_command.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/nonexistent_command.py#L1): [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/nonexistent_command.py#L3)(api):**
### *recipes* / [engine\_tests/recipe\_paths](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/recipe_paths.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/recipe_paths.py#L7): [recipe_engine/path](#recipe_modules-path), [recipe_engine/python](#recipe_modules-python), [recipe_engine/step](#recipe_modules-step)

Tests that recipes have access to names, resources and their package.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/recipe_paths.py#L13)(api):**
### *recipes* / [engine\_tests/undeclared\_method](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/undeclared_method.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/undeclared_method.py#L7): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/python](#recipe_modules-python), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/undeclared_method.py#L19)(api, from_recipe, attribute, module):**
### *recipes* / [engine\_tests/unicode](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/unicode.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/unicode.py#L6): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/unicode.py#L11)(api):**
### *recipes* / [engine\_tests/whitelist\_steps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/whitelist_steps.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/whitelist_steps.py#L10): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

Tests that step_data can accept multiple specs at once.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipes/engine_tests/whitelist_steps.py#L19)(api, fakeit):**
### *recipes* / [generator\_script:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script/example.py#L7): [recipe_engine/generator_script](#recipe_modules-generator_script), [recipe_engine/json](#recipe_modules-json), [recipe_engine/path](#recipe_modules-path), [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/generator_script/example.py#L20)(api, script_name, script_env):**
### *recipes* / [json:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/example.py#L5): [recipe_engine/json](#recipe_modules-json), [recipe_engine/path](#recipe_modules-path), [recipe_engine/python](#recipe_modules-python), [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/json/example.py#L15)(api):**
### *recipes* / [path:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/example.py#L5): [recipe_engine/path](#recipe_modules-path), [recipe_engine/platform](#recipe_modules-platform), [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/path/example.py#L14)(api):**
### *recipes* / [platform:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/example.py#L5): [recipe_engine/platform](#recipe_modules-platform), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/platform/example.py#L10)(api):**
### *recipes* / [properties:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/example.py#L7): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/properties/example.py#L17)(api, test_prop, param_name_test):**
### *recipes* / [python:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/example.py#L7): [recipe_engine/python](#recipe_modules-python), [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

Launches the repo bundler.

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/python/example.py#L14)(api):**
### *recipes* / [raw\_io:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/example.py#L5): [recipe_engine/path](#recipe_modules-path), [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/python](#recipe_modules-python), [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/raw_io/example.py#L14)(api):**
### *recipes* / [shutil:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/example.py#L8): [recipe_engine/path](#recipe_modules-path), [recipe_engine/shutil](#recipe_modules-shutil), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/shutil/example.py#L25)(api):**
### *recipes* / [step:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/example.py#L7): [recipe_engine/path](#recipe_modules-path), [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/example.py#L27)(api, bad_return, raise_infra_failure, access_invalid_data, timeout):**
### *recipes* / [step:tests/active\_result](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/active_result.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/active_result.py#L5): [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/active_result.py#L10)(api):**
### *recipes* / [step:tests/defer](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/defer.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/defer.py#L5): [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/defer.py#L9)(api):**
### *recipes* / [step:tests/nested](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/nested.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/nested.py#L6): [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/nested.py#L11)(api):**
### *recipes* / [step:tests/stdio](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/stdio.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/stdio.py#L5): [recipe_engine/raw_io](#recipe_modules-raw_io), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/stdio.py#L11)(api):**
### *recipes* / [step:tests/subannotations](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/subannotations.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/subannotations.py#L5): [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/subannotations.py#L7)(api):**
### *recipes* / [step:tests/timeout](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/timeout.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/timeout.py#L8): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/timeout.py#L19)(api, timeout):**
### *recipes* / [step:tests/trigger](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/trigger.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/trigger.py#L7): [recipe_engine/properties](#recipe_modules-properties), [recipe_engine/step](#recipe_modules-step)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/step/tests/trigger.py#L16)(api, command):**
### *recipes* / [tempfile:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile/example.py#L5): [recipe_engine/tempfile](#recipe_modules-tempfile)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/tempfile/example.py#L9)(api):**
### *recipes* / [time:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/example.py#L7): [recipe_engine/step](#recipe_modules-step), [recipe_engine/time](#recipe_modules-time)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/time/example.py#L13)(api):**
### *recipes* / [uuid:example](https://github.com/luci/recipes-py/tree/master/recipe_modules/uuid/example.py)

[DEPS](https://github.com/luci/recipes-py/tree/master/recipe_modules/uuid/example.py#L5): [recipe_engine/step](#recipe_modules-step), [recipe_engine/uuid](#recipe_modules-uuid)

&mdash; **def [RunSteps](https://github.com/luci/recipes-py/tree/master/recipe_modules/uuid/example.py#L11)(api):**
