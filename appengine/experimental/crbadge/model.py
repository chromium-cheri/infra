from google.appengine.ext import ndb


class Badge(ndb.model):
  badge_name = ndb.StringProperty()
  level_1 = ndb.IntegerProperty()
  level_2 = ndb.IntegerProperty()
  level_3 = ndb.IntegerProperty()
  ascending = ndb.BooleanProperty()
  title = ndb.StringProperty()
  description = ndb.StringProperty()
  icon = ndb.StringProperty()


class UserData(ndb.model):
  badge_name = ndb.StringProperty()
  email = ndb.StringProperty()
  value = ndb.IntegerProperty()
  visible = ndb.BooleanProperty()
