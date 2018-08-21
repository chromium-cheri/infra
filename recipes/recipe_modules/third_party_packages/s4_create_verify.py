
def _run_test(self, workdir, spec, cipd_spec):
  script = spec.create.verify.test[0]
  rest = spec.create.verify.test[1:] + [cipd_spec.local_pkg_path]
  self._run_script(spec.guest_dir(workdir).join(script), *rest)

