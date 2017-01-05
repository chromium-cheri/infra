# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Provides composable and validatable schema for configuration.

The composable schema supports basic validation internally and more flexible
validation via functions defined by users. Sample:
  def validateEvenNumber(config):
    assert isinstance(config, Number) and isinstance(config.value, int)
    if config.value % 2 == 0:
      return True, None
    return False, 'Only accept even number, but got %d' % config.value
"""

import collections
import copy
import re
import types


_UNSET = object()


class BadConfig(Exception):
  """Customized exception with the path to the bad config."""

  def __init__(self, message, config_name=None):
    """
    Args:
      message (str): The error message.
      config_name (str): Optional. The name of the bad config.
    """
    super(BadConfig, self).__init__(message)
    self._path = [config_name] if config_name else []

  def AddParentConfigName(self, name):
    """Adds the parent config name to the path to the bad config."""
    self._path.insert(0, name)

  def GetConfigPath(self):
    """Returns the full path to the bad config."""
    return '->'.join(self._path)

  def __str__(self):
    return '%s (%s)' % (self.message, self.GetConfigPath())

  def __repr__(self):
    return str(self)


def ValidateType(instance, types, name=None):
  """Validates the type of the instance and raises an Exception as needed.

  Args:
    instance (object): The object instance to test its type.
    types (type, or tuple of type): The types to test against the object.
    name (str): Optional. The name of the object instance.
  """
  if not isinstance(instance, types):
    raise BadConfig('Expected %r to be of %r' % (instance, types), name)


class ConfigBase(object):
  """"The interface for all config schema types."""

  def __init__(self, required=True, nullable=False, default=_UNSET,
               validation_function=_UNSET):
    """
    Args:
      required (bool): If it is True, this config must be set or a default value
        must be provided.
      nullable (bool): If it is True, None is a valid value for this config.
      default (object): The default value for this config if not set explicitly.
        A deep copy of the default value will be used instead of the original.
      validation_function (function): A function for additional validation of
        the config. It takes a ConfigBase instance as the input, and returns:
          * None if validation passes or
          * 'An error message as a string' if validation fails
        By default, it is a non-op.
    """
    if not required and default is _UNSET:
      raise BadConfig('A config should have a default value if not required.')
    if validation_function is not _UNSET:
      ValidateType(validation_function, types.FunctionType)
    self._required = required
    self._nullable = nullable
    self._default = default
    self._validation_function = validation_function
    self._bound = False

  @property
  def required(self):
    """Returns True if this config must be set or a default must be provided."""
    return self._required

  @property
  def has_default(self):
    """Returns True if a default is provided."""
    return self._default is not _UNSET

  @property
  def default(self):
    """Returns the default and raise Exception if it is not provided."""
    assert self.has_default, 'Default was inaccessible if not provided.'
    return self._default

  @property
  def bound(self):
    """Returns True if this config was bound with a value."""
    return self._bound

  @property
  def value(self):
    """Returns the native value of this config object."""
    return self

  def Bind(self, value):
    """Binds the given value to this config object. Could only be bound once."""
    assert not self._bound, 'Bound twice.'

    self._Set(value)

    if self._validation_function is not _UNSET:
      error_message = self._validation_function(self)
      if error_message:
        raise BadConfig(error_message)

    self._bound = True

  @property
  def is_default(self):
    """Returns True if the config is set to the default value."""
    return self == self._default

  def _Set(self, value):
    """Sets the value to this config."""
    raise NotImplementedError

  def __eq__(self, other):
    """Returns True if this config is equal to the given ``other``."""
    raise NotImplementedError

  def ToJsonish(self, render_default=False):
    """Returns the value of this config object as primitive python types.

    Args:
      render_default (bool): Be default, if a config is not required and it is
        not set or set to the default value, it won't be included in the parent
        config's jsonish. This behavior could be overriden by a True value here.
    """
    raise NotImplementedError


class Group(ConfigBase, collections.Mapping):
  """A dict-like config of predefined keys but different schema for values.

  A group should not have default value set.
  """

  def __init__(self, required=True, nullable=False, default=_UNSET,
               validation_function=_UNSET, empty_ok=False, **config_map):
    """
    Args:
      empty_ok (bool): If it is True, empty group is acceptable.
      config_map (dict): Mapping from a config name to a ConfigBase instance.
    """
    assert default is _UNSET, 'Specify default in sub-config instead of group.'
    super(Group, self).__init__(
        required=required, default=default, nullable=nullable,
        validation_function=validation_function)
    assert config_map, 'A Group without a config map is meaningless.'
    self._config_map = config_map
    self._empty_ok = empty_ok

  def _Get(self, name):
    assert self._bound, 'Not bound with value yet.'
    if self._config_map is None:
      raise KeyError('None has no %r' % name)

    return self._config_map[name].value

  def __getattr__(self, name):
    return self._Get(name)

  def __getitem__(self, name):
    return self._Get(name)

  def __iter__(self):
    assert self._bound, 'Not bound with value yet.'
    return iter(self._config_map or {})

  def __len__(self):
    assert self._bound, 'Not bound with value yet.'
    return len(self._config_map or {})

  def __eq__(self, other):
    assert self._bound, 'Not bound with value yet.'
    if self._config_map is None:
      return other is None

    if not isinstance(other, collections.Mapping):
      return False

    if len(self) != len(other):
      return False
    return all(k in other and v == other[k] for k, v in self.iteritems())

  def _Set(self, data):
    if data is None and self._nullable:
      self._config_map = None
      return

    ValidateType(data, collections.Mapping)

    if not data:
      if not self._empty_ok:
        raise BadConfig('Empty dict not accepted.')
      self._config_map = {}
      return

    # Apply the values.
    copied_data = dict(data)
    for name, config in self._config_map.iteritems():
      data_to_bind = None
      if name in copied_data:
        # Data is provided from input.
        data_to_bind = copied_data.pop(name)
      elif config.required:
        # Data is not provided from input, but config is required.
        if config.has_default:  # Use default.
          data_to_bind = config.default
        else:
          raise BadConfig('Required, no default, and not set.', name)

      try:
        config.Bind(data_to_bind)
      except BadConfig as e:
        e.AddParentConfigName(name)
        raise e

    # Verify that there is no remaining and unknown config key.
    if copied_data:
      raise BadConfig('Unknown configs: %r' % copied_data.keys())

  @property
  def is_default(self):
    return all(v.is_default for v in self._config_map.values())

  def ToJsonish(self, render_default=False):
    if self._config_map is None:
      return None

    # TODO
    return dict(sorted([
        (n, v.ToJsonish(render_default))
        for n, v in self._config_map.iteritems()
        if not v.is_default or render_default],
        key=lambda x: x[0]))


class Dict(ConfigBase, collections.Mapping):
  """A dict-like config with variable keys but unified schema for all values."""

  def __init__(self, schema_function, empty_ok=False, **kwargs):
    """
    Args:
      schema_function (function): A function returning a ConfigBase instance as
        the schema for the values in the dict.
      empty_ok (bool): If it is True, empty dict is acceptable.
    """
    super(Dict, self).__init__(**kwargs)
    ValidateType(schema_function, types.FunctionType)
    ValidateType(schema_function(), ConfigBase)
    self._schema_function = schema_function
    self._empty_ok = empty_ok
    self._data = _UNSET

  def _Get(self, name):
    assert self._bound, 'Not bound with value yet.'
    if self._data is None:
      raise KeyError('None is not keyable.')
    return self._data[name].value

  def __getattr__(self, name):
    return self._Get(name)

  def __getitem__(self, name):
    return self._Get(name)

  def __iter__(self):
    assert self._bound, 'Not bound with value yet.'
    return iter(self._data or {})

  def __len__(self):
    assert self._bound, 'Not bound with value yet.'
    return len(self._data or {})

  def __eq__(self, other):
    assert self._bound, 'Not bound with value yet.'
    if self._data is None:
      return other is None

    if not isinstance(other, collections.Mapping):
      return False

    if len(self) != len(other):
      return False
    return all(k in other and v == other[k] for k, v in self.iteritems())

  def __repr__(self):
    assert self._bound, 'Not bound with value yet.'
    return repr(self._data)

  def __str__(self):
    assert self._bound, 'Not bound with value yet.'
    return str(self._data)

  def _Set(self, data):
    if data is None and self._nullable:
      self._data = None
      return

    ValidateType(data, collections.Mapping)

    if not data and not self._empty_ok:
      raise BadConfig('Empty dict not accepted.')

    self._data = {}
    for name, value in data.iteritems():
      schema = self._schema_function()
      try:
        schema.Bind(value)
      except BadConfig as e:
        e.AddParentConfigName(name)
        raise e
      self._data[name] = schema

  def ToJsonish(self, render_default=False):
    if self._data is None:
      return None

    # TODO
    return dict(sorted([
        (n, v.ToJsonish(render_default))
        for n, v in self._data.iteritems()
        if not v.is_default or render_default],
        key=lambda x: x[0]))


class List(ConfigBase, collections.Sequence):
  """A list-like repeatable config with unified schema for all elements."""

  def __init__(self, schema_function, empty_ok=False, **kwargs):
    """
    Args:
      schema_function (function): A function returning a ConfigBase instance.
      empty_ok (bool): If it is True, empty list is acceptable.
    """
    super(List, self).__init__(**kwargs)
    ValidateType(schema_function, types.FunctionType)
    ValidateType(schema_function(), ConfigBase)
    self._schema_function = schema_function
    self._empty_ok = empty_ok
    self._data = _UNSET

  def __getitem__(self, index):
    assert self._bound, 'Not bound with value yet.'
    if self._data is None:
      raise IndexError('None is not indexable.')
    return self._data[index].value

  def __len__(self):
    assert self._bound, 'Not bound with value yet.'
    return len(self._data or [])

  def __eq__(self, other):
    assert self._bound, 'Not bound with value yet.'
    if self._data is None:
      return other is None

    if not isinstance(other, collections.Sequence):
      return False

    if len(self) != len(other):
      return False
    return all(v == other[i] for i, v in enumerate(self._data))

  def __repr__(self):
    assert self._bound, 'Not bound with value yet.'
    return repr(self._data)

  def __str__(self):
    assert self._bound, 'Not bound with value yet.'
    return str(self._data)

  def _Set(self, data):
    if data is None and self._nullable:
      self._data = None
      return

    ValidateType(data, (list, tuple))

    if not data and not self._empty_ok:
      raise BadConfig('Empty list not accepted.')

    self._data = []
    for index, value in enumerate(data):
      datum = self._schema_function()
      try:
        datum.Bind(value)
      except BadConfig as e:
        e.AddParentConfigName('[%d]' % index)
        raise e
      self._data.append(datum)

  def ToJsonish(self, render_default=False):
    assert self._bound, 'Not bound with value yet.'
    if self._data is None:
      return None
    return [i.ToJsonish(render_default) for i in self._data]


class Scalar(ConfigBase):
  """Provides a scalar config which holds a primitive type like int, etc."""
  def __init__(self, *inner_types, **kwargs):
    """
    Args:
      inner_types (list): One or multiple primitive python types like str, etc.
    """
    super(Scalar, self).__init__(**kwargs)
    for t in (dict, list, tuple):
      if t in inner_types:
        raise BadConfig('Scalar does not support %s' % t.__name__)
    self._inner_types = inner_types
    self._data = _UNSET

  def __eq__(self, other):
    assert self._bound, 'Not bound with value yet.'
    return type(self._data) == type(other) and self._data == other

  def __repr__(self):
    assert self._bound, 'Not bound with value yet.'
    return repr(self._data)

  def __str__(self):
    assert self._bound, 'Not bound with value yet.'
    return str(self._data)

  @property
  def value(self):
    assert self._bound, 'Not bound with value yet.'
    return self._data

  def _Set(self, data):
    if not self._nullable or data is not None:
      ValidateType(data, self._inner_types)
      self._ExtraValidation(data)
    self._data = data

  def ToJsonish(self, render_default=True):
    assert self._bound, 'Not bound with value yet.'
    return self._data

  def _ExtraValidation(self, data):
    """A hook to provide extra validation in sub-classes."""
    pass


class Number(Scalar):
  """Utility for numbers like int, float, long, etc.."""
  def __init__(self, inner_type, min_value=_UNSET, max_value=_UNSET, **kwargs):
    """
    Args:
      inner_type (type): The type for the value.
      min_value (object): The minimum value of this.
      max_value (object): The maximum value of this.
    """
    super(Number, self).__init__(inner_type, **kwargs)
    self._min_value = min_value
    self._max_value = max_value

  def _ExtraValidation(self, data):
    if self._min_value is not _UNSET and data < self._min_value:
      raise BadConfig(
          'Minimum value is %r, but got %r' % (self._min_value, data))
    if self._max_value is not _UNSET and data > self._max_value:
      raise BadConfig(
          'Maximum value is %r, but got %r' % (self._max_value, data))


class String(Scalar):
  """Utility for string types like str and unicode with checking by regex."""
  def __init__(self, inner_type=str, empty_ok=False, regex_pattern=_UNSET,
               **kwargs):
    """
    Args:
      inner_type (type): The type for the value. Default is str.
      empty_ok (bool): If it is True, an empty string is acceptable.
      regex_pattern (str): The regex pattern to validate the value.
    """
    super(String, self).__init__(inner_type, **kwargs)
    self._empty_ok = empty_ok
    if regex_pattern is _UNSET:
      self._regex = _UNSET
    else:
      self._regex = re.compile(regex_pattern)

  def _ExtraValidation(self, data):
    if not self._empty_ok and len(data) == 0:
      raise BadConfig('Empty value is not acceptable.')
    if self._regex is not _UNSET and not self._regex.match(data):
      raise BadConfig('%r not match regex %r' % (data, self._regex.pattern))
