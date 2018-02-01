import json

path_to_list = '/opt/cros_devices.json'

try:
  with open(path_to_list) as f:
    devices = json.load(f)
    if not isinstance(devices, list):
      raise TypeError('Devices json file not a list.')
    print 'got devices:'
    print devices
except Exception:
  logging.exception('Unable to read device list %s.', path_to_list)
  raise
