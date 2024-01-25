create {
  source {
    script {
      name: ["pull_current_amd_drivers.py"]
      use_fetch_checkout_workflow: true
    }
  }
}

upload {
  universal: true
  # This is a hack to allow us to generate Windows packages on Linux. We can
  # get strange network hangs when trying to access the AMD driver site from
  # certain Windows machines, including the ones used for CI 3PP builds.
  pkg_name_override: "amd_rx_5500_xt_drivers/windows-amd64"
}