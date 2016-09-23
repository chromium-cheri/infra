"""Classes that implement the issue peek page and related forms."""

from framework import servlet
from framework import permissions
from services import features_svc

class HotlistIssues(servlet.Servlet):
  """"HotlistIssues is a page that shows the issues of one hotlist."""

  _PAGE_TEMPLATE = 'features/hotlist-issues-page.ezt'

  def AssertBasePermission(self, mr):
    """Check that the user has permission to even visit this page."""
    super(HotlistIssues, self).AssertBasePermission(mr)
    try:
      hotlist = self._GetHotlist(mr)
    except features_svc.NoSuchHotlistException:
      return
    permit_view = permissions.CanViewHotlist(
        mr.auth.effective_ids, hotlist
        )
    if not permit_view:
      raise permissions.PermissionException(
        'User is not allowed to view this hotlist')

  def GatherPageData(self, mr):
    """Build up a dictionary of data values to use when rendering the page.

    Args:
      mr: commonly usef info parsed from the request.

    Returns:
      Dict of values used by EZT for rendering the page.
    """
    if mr.hotlist_ID is None:
      self.abort(404, 'no hotlist specified')
    with self.profiler.Phase('finishing getting hostlist'):
      hotlist = self._GetHotlist(mr)
      if hotlist is None:
        self.abort(404, 'hostlist not found')
    return {
        'hotlist': hotlist,
        }

  def _GetHotlist(self, mr):
    """Retrieve the current hostlist."""
    if mr.hotlist_ID is None:
      return None
    #TODO(jojwang): make mr.hotlist ID earlier, somewhere in monorailrequest.py
    hotlist = self.services.features.GetHotlist( mr.cnxn, int(mr.hotlist_ID))
    return hotlist

###  def _MakeHotlistAndCommentViews(self, mr, hotlist, ):
