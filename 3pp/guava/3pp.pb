create {
  source {
    #url {
    #  download_url: "https://repo1.maven.org/maven2/com/google/guava/guava/25.1-android/guava-25.1-android.jar"
    #  version: "25.1"
    #}
    script: { name: "3pp_fetch.py" }
    subdir: "lib"
  }

  #build {
  #  install: "3pp_install.sh"
  #}
}

upload {
  pkg_prefix: "chromium/third_party"
  universal: true
}
