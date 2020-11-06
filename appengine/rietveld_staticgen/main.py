import traceback


def process_page(request):
  try:
    params = request.get_json(force=True, silent=True)
    path = params['path']
    page_type = params['type']
    private = params['private']

    return '', 200
  except:
    traceback.print_exc()
    return '', 500

