import asyncio
import time
import urllib.error
import urllib.request

import aiohttp

import config
import fetch
import pages
import query
import storage
import thread_pool



start = time.time()
count = 0

async def _process_task(content_fn, fetcher, rietveld_path, gs_path, private):
  global count
  content, content_type, status = await fetcher.fetch(rietveld_path)
  if status == 200:
    content = await content_fn(content)
  await storage.client.upload(gs_path, content, content_type, private)
  count += 1
  if count % 100 == 0:
    print('Run %d tasks (at %d tasks/min)' %
        (count, 60 * count / (time.time() - start)))


async def _get_tasks(fetcher):
  private_issues_query = query.Query('Issue')
  private_issues_query.query.add_filter('private', '=', True)
  private_issues = set(path[0] for path in private_issues_query.fetch())

  tasks = []
  for path in query.Query('Issue').fetch():
    issue = path[0]
    tasks.append(
        asyncio.create_task(
            _process_task(
                content_fn=pages.process_issue,
                fetcher=fetcher,
                rietveld_path=f'/{issue}',
                gs_path=f'{issue}/index.html',
                private=issue in private_issues)))

  await asyncio.gather(*tasks)

  tasks = []
  for path in query.Query('PatchSet').fetch():
    issue, patch_set = path
    tasks.append(
        asyncio.create_task(
            _process_task(
                content_fn=pages.process_patch_set,
                fetcher=fetcher,
                rietveld_path=f'/{issue}/patchset/{patch_set}',
                gs_path=f'/{issue}/patchset/{patch_set}',
                private=issue in private_issues)))

  for path in query.Query('Patch').fetch():
    issue, patch_set, patch = path
    tasks.append(
        asyncio.create_task(
            _process_task(
                content_fn=pages.process_patch,
                fetcher=fetcher,
                rietveld_path=f'/{issue}/patch/{patch_set}/{patch}',
                gs_path=f'/{issue}/patch/{patch_set}/{patch}',
                private=issue in private_issues)))

  return tasks


async def main():
  config.get_config_from_args()
  async with aiohttp.ClientSession() as session:
    fetcher = fetch.Fetcher(session)
    tasks = _get_tasks(fetcher)
    await asyncio.gather(tasks)


if __name__ == '__main__':
  asyncio.run(main())
