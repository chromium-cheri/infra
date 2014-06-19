#compdef run.py

# TODO(iannucci): Add deep completion support for tools, facilitated by run.py

_arguments \
  '1:module:('"$(_call_program infra_run "$words[1]" --complete)"')' \
  '*: :_files'

# vim: ft=sh:
