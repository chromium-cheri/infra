 create {
   platform_re: "linux-amd64"
   source { git {
     repo: "https://github.com/libexpat/libexpat"
     # This forces 3pp to pick up R_2_2_9
     tag_pattern: "R_2_2_%s"
    }
    subdir: "expat"
   }
   build {
    tool: "autoconf"
   }
 }

 upload { pkg_prefix: "static_libs" }
