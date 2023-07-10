# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "linux-amd64|windows-.*"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
  }
  build {}
}

create {
  platform_re: "mac-amd64"
  source {
    url {
      download_url: "https://downloads.puppetlabs.com/mac/puppet7/10.14/x86_64/puppet-agent-7.9.0-1.osx10.14.dmg"
      version: "7.9.0"
      extension: ".dmg"
    }
    unpack_archive: false
  }
  build {}
}

create {
  platform_re: "mac-amd64"
  source {
    url {
      download_url: "https://downloads.puppetlabs.com/mac/puppet7/10.15/x86_64/puppet-agent-7.23.0-1.osx10.15.dmg"
      version: "7.23.0"
      extension: ".dmg"
    }
    unpack_archive: false
  }
  build {}
}

create {
  platform_re: "mac-amd64"
  source {
    url {
      download_url: "https://downloads.puppetlabs.com/mac/puppet7/11/x86_64/puppet-agent-7.23.0-1.osx11.dmg"
      version: "7.23.0"
      extension: ".dmg"
    }
    unpack_archive: false
  }
  build {}
}

create {
  platform_re: "mac-amd64"
  source {
    url {
      download_url: "https://downloads.puppetlabs.com/mac/puppet7/12/x86_64/puppet-agent-7.23.0-1.osx12.dmg"
      version: "7.23.0"
      extension: ".dmg"
    }
    unpack_archive: false
  }
  build {}
}

create {
  platform_re: "mac-arm64"
  source {
    url {
      download_url: "https://downloads.puppetlabs.com/mac/puppet7/11/arm64/puppet-agent-7.23.0-1.osx11.dmg"
      version: "7.23.0"
      extension: ".dmg"
    }
    unpack_archive: false
  }
  build {}
}

create {
  platform_re: "mac-arm64"
  source {
    url {
      download_url: "https://downloads.puppetlabs.com/mac/puppet7/12/arm64/puppet-agent-7.23.0-1.osx12.dmg"
      version: "7.23.0"
      extension: ".dmg"
    }
    unpack_archive: false
  }
  build {}
}

upload { pkg_prefix: "tools" }
