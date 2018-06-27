import webapp2
import urllib
import json

class userComments(webapp2.RequestHandler):
    def get(self):
       # Create the handler's response "Hello World!" in plain text.
       #url = "https://chromium.googlesource.com/chromium/+log/?format=JSON"
       #response = urllib.urlopen(url)
       #data = json.loads((response.read())[4:])
       #comments = self.services.issues.GetCommentsByUser(cnxn, tyreej)
       self.response.headers['Content-Type'] = 'text/plain'
       self.response.out.write("Hello World")
