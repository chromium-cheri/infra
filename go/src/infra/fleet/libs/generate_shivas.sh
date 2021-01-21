#!/bin/bash
# Generates structs to use with shivas

declare -a ignore
declare -a prereqs
declare -a commands
declare -A caps

output_file="shivas.go"
prereqs=( "gojson" "shivas" "gofmt" )
ignore=( "help" "asset" "dut" "rpm" )

follow_words=( "slots" "prototype" )
caps["slots"]="Slots"
caps["prototype"]="Prototype"
caps["vm"]="VM"

function checkPrereqs() {
  for prereq in "${prereqs[@]}"; do
    which "${prereq}" &>/dev/null
    if [[ $? != 0 ]]; then
      echo "${prereq} not in "'$PATH' >&2
      exit 1
    fi
  done
}

function containsElement() {
  local e match="$1"
  shift
  for e; do [[ "$e" == "$match" ]] && return 0; done
  return 1
}

function getShivasCommands() {
  shivas get 2>&1 | sed -n '/^Commands:/,/^$/p' | tail -n+2 | head -n-1 | awk '{print $1}'
}

function createHeader() {
  echo -ne 'package shivas\n' > "${output_file}"
}

function populateStructs() {
  for command in "${commands[@]}"; do
    containsElement "${command}" "${ignore[@]}" && continue
    struct_name="$(echo $command | sed 's/-//g')"
    for cap in "${!caps[@]}"; do
      struct_name="$(sed 's/'${cap}'/'${caps[$cap]}'/' <<< ${struct_name})"
    done
    echo "Reading: $command"
    struct_name="$(tr '[:lower:]' '[:upper:]' <<< ${struct_name:0:1})${struct_name:1}"
    if [[ "${struct_name}" = "Vm" ]]; then
      exported_cmd="VM"
    fi
    echo -ne "// ${struct_name} can receive 'shivas get ${command} -json'" >> "${output_file}"
    echo $command $struct_name
    shivas get "${command}" -json |\
        gojson |\
        sed -e 's/^type Foo/type '"${struct_name}"'/' -e '/package main/d'\
        >> "${output_file}"
  done
}

function main() {
  checkPrereqs
  commands=( $(getShivasCommands) )

  createHeader
  populateStructs
  gofmt -w "${output_file}"
  if [[ $? != 0 ]]; then
    echo "${output_file} generation failed." >&2
    exit 1
  else
    exit 0
  fi
}

main "$@"
