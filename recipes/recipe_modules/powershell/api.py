# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property


class PowershellAPI(recipe_api.RecipeApi):
  """ API to execute powershell scripts """

  def __call__(self,
               name,
               command,
               logs=None,
               args=None,
               unbuffered=True,
               venv=None,
               **kwargs):
    psexec = self.resource('psexec.py')
    cmd_args = ['--command', command]
    if logs:
      cmd_args += ['--logs'] + logs
    if args:
      cmd_args += ['--'] + args
    res = self.m.python(
        'PowerShell> {}'.format(name),
        psexec,
        args=cmd_args,
        stdout=self.m.json.output(),
        ok_ret='any')
    step_res = res.stdout
    if step_res:
      for k, v in step_res.items():
        res.presentation.logs[k] = v
    if not step_res['res']['Success']:
      res = step_res['res']
      raise self.m.step.StepFailure('Failed {}'.format(
          res['ErrorInfo']['Message']))
    return step_res
