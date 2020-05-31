import aiohttp

import auth
import config


class Fetcher:
  def __init__(self, session):
    self.session = session

  async def fetch(self, path):
    url = f'https://{config.domain}/{path}'
    headers = auth.authenticator.get_auth_headers()
    async with self.session.get(url, headers=headers) as response:
      content = await response.read()
      content_type = response.headers.get('content-type')
      status = response.status
    return content, content_type, status
