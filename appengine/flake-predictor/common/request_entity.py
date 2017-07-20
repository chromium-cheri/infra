from google.appengine.ext import ndb
from google.appengine.ext.ndb import msgprop

from protorpc import messages

class Status(messages.Enum):
  PENDING = 0
  RUNNING = 1
  COMPLETED = 2
  FAILED = 3

class Request(ndb.Model):
  """ndb model for findit API requests

  ndb model for storing information about findit
  requests and what the status of those requests
  are.
  """
  master_name = ndb.StringProperty()
  builder_name = ndb.StringProperty()
  build_number = ndb.IntegerProperty()
  step_name = ndb.StringProperty()
  test_name = ndb.StringProperty()
  swarming_id = ndb.StringProperty()
  status = msgprop.EnumProperty(Status, required=True)

  @staticmethod
  def create_request(master_name, builder_name, build_number, step_name,
               test_name):
    r = Request()
    r.master_name = master_name
    r.builder_name = builder_name
    r.build_number = build_number
    r.step_name = step_name
    r.test_name = test_name
    r.swarming_id = None
    r.status = Status.PENDING
    return r

  def check_status(self):
    return self.status

  def save(self):
    key  = self.put()
    return key

  def delete(self):
    self.key.delete()

  @staticmethod
  def get_by_key(key):
    return key.get()

def save_many(list_of_entities):
  ''' batch save '''
  list_of_keys = ndb.put_multi(list_of_entities)
  return list_of_keys

def get_many(list_of_keys):
  ''' batch retrieve '''
  list_of_entities = ndb.get_multi(list_of_keys)
  return list_of_entities

def delete_many(list_of_keys):
  ''' batch delete '''
  ndb.delete_multi(list_of_keys)
