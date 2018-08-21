def run_script(api, *args, **kwargs):
  script_name = args[0].pieces[-1]
  step_name = ' '.join([script_name]+list(args[1:]))

  if script_name.endswith('.sh'):
    cmd = ['bash'] + list(args)

    # On windows, we use the bash.exe that ships with git-for-windows,
    # cheating a bit by injecting a `git-bash` script into $PATH, and then
    # running the desired script with `git bash` instead of `bash`.
    env_prefixes={}
    if api.platform.is_win:
      env_prefixes['PATH'] = [api.third_party_packages.resource('win_support')]
      cmd = ['git'] + cmd

    with api.context(env_prefixes=env_prefixes):
      return api.step(step_name, cmd, **kwargs)

  elif script_name.endswith('.py'):
    return api.python(step_name, cmd, **kwargs)

  else:
    assert False, 'scriptname must end with either ".sh" or ".py"'
