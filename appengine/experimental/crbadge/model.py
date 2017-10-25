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


# The parent of this model is a Badge, and id is the email.
class UserData(ndb.model):
  badge = ndb.StringProperty()
  email = ndb.StringProperty()
  value = ndb.IntegerProperty()
  visible = ndb.BooleanProperty()
