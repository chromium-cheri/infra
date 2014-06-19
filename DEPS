deps = {
  "build":
    "https://chromium.googlesource.com/chromium/tools/build.git",

  "depot_tools":
    "https://chromium.googlesource.com/chromium/tools/depot_tools.git",
}

hooks = [
  {
    "pattern": ".",
    "action": [
      "python", "-m", "infra.tools.bootstrap.get_appengine", "--dest=.",
    ],
  },
]

recursion = 1
