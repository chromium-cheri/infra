import urllib.error
import urllib.request

import auth
import config
import pages
import query
import storage
import thread_pool


def _fetch(path):
  request = urllib.request.Request(
      url=f'https://{config.domain}/{path}',
      headers=auth.authenticator.get_auth_headers())

  try:
    with urllib.request.urlopen(request) as response:
      content = response.read()
      content_type = response.getheader('Content-Type')
      status = response.code
  except urllib.error.HTTPError as error:
    content = (
        'The crawled Rietveld instance returned {error.strerror} when serving '
        'this page.')
    content_type = 'text/plain; charset=utf-8'
    status = error.code

  return content, content_type, status


def _process_task(process_content_fn, rietveld_path, gs_path, private):
  content, content_type, status = _fetch(rietveld_path)
  if status == 200:
    content = process_content_fn(content)
  storage.client.upload(gs_path, content, content_type, private)


def _get_tasks():
  private_issues_query = query.Query('Issue')
  private_issues_query.query.add_filter('private', '=', True)
  private_issues = set(path[0] for path in private_issues_query.fetch())

  for path in query.Query('Issue').fetch():
    issue = path[0]
    private = issue in private_issues
    rietveld_path = f'/{issue}'
    gs_path = f'{issue}/index.html'
    yield pages.process_issue, rietveld_path, gs_path, private

  for path in query.Query('PatchSet').fetch():
    issue, patch_set = path
    private = issue in private_issues
    rietveld_path = gs_path = f'/{issue}/patchset/{patch_set}'
    yield pages.process_patch_set, rietveld_path, gs_path, private

  for path in query.Query('Patch').fetch():
    issue, patch_set, patch = path
    private = issue in private_issues
    rietveld_path = gs_path = f'/{issue}/patch/{patch_set}/{patch}'
    yield pages.process_patch, rietveld_path, gs_path, private


def main():
  config.get_config_from_args()

  tasks = _get_tasks()
  pool = thread_pool.ThreadPool(_process_task, tasks)
  pool.join()


if __name__ == '__main__':
  main()
