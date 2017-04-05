import logging

from gae_libs.handlers.base_handler import BaseHandler, Permission
from infra_api_clients.codereview.gerrit import Gerrit
from model.wf_config import FinditConfig


class GerritTest(BaseHandler):
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    settings = FinditConfig().Get().code_review_settings
    gerrit = Gerrit('chromium-review.googlesource.com', settings)
    test_cl = 'I676dc556d7b5d570114527c0978efe4b000063d1'
    landed_cl = 'I7f66eb2ca660c0c6b8d1f859cd746a15453611ec'
    logging.debug(gerrit._server_hostname)
    data = gerrit.GetClDetails(test_cl)
    logging.info(data)
    data = gerrit.GetClDetails(landed_cl)
    logging.info(data)
    gerrit.AddReviewers(test_cl, ['prasadv@chromium.org'])
    gerrit.PostMessage(test_cl, 'This is only a test, please ignore.')
    gerrit.CreateRevert('Testing findit\'s usage of gerrit api', landed_cl)
    gerrit.PostMessage(landed_cl, 'This revert is only a test please ignore.')
    self._SendResponse(None, data, 200)
