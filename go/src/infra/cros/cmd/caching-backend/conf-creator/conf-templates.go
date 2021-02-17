// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

var keepalivedTemplate = `vrrp_instance CacheServer {
  state {{ if eq .Backup 1 }} MASTER {{ else }} BACKUP {{ end }}
  interface eno1
  virtual_router_id 51
  priority {{ if eq .Backup 1 }} 150 {{ else }} 99 {{ end }}
  advert_int 1
  unicast_peer {
    {{ .UnicastPeer }}
  }
  authentication {
        auth_type PASS
        auth_pass PASSWORD
  }
  virtual_ipaddress {
        {{ .Vip }}
  }
}
`

var nginxTemplate = `user www-data;
worker_processes auto;
worker_rlimit_nofile 1024;

pid        /var/run/nginx.pid;
error_log  /var/log/nginx/error.log error;

events {
  accept_mutex on;
  accept_mutex_delay 500ms;
  worker_connections 1024;
}

http {
  include       /etc/nginx/mime.types;
  default_type  application/octet-stream;
  log_format main '$remote_addr - $remote_user [$time_local] "$request" '
                  '$status $body_bytes_sent "$http_referer" '
                  '"$http_user_agent" "$http_x_forwarded_for"';
  proxy_cache_path  /var/cache/nginx levels=1:2 keys_zone=google-storage:80m
                    max_size={{ .CacheSizeInGB }}g inactive=720h;
  # gs_cache upstream definition.
  upstream gs_archive_servers {
    {{ if eq .Backup 1 }}
    server 127.0.0.1:8000 fail_timeout=10s;
    {{else}}
    server {{ .UnicastPeer }}:{{ .Port }} fail_timeout=10s;
    server 127.0.0.1:8000 backup;
    {{ end }}
  }
  server {
    listen *:8082;
    # TODO(guocb) Remove this after removing provision branch using gs_cache.
    listen *:8888;
    listen unix:/run/nginx.sock;
    server_name           gs-cache;
    add_header            'Cache-Control' 'public, max-age=3153600';
    add_header            'X-Cache' '$upstream_cache_status';
    index  index.html index.htm index.php;
    access_log            /var/log/nginx/gs-cache.access.log main;
    error_log             /var/log/nginx/gs-cache.error.log;
    location / {
      proxy_cache_lock on;
      proxy_cache_lock_timeout 900s;
      proxy_cache_bypass $http_x_no_cache;
      expires max;
      proxy_pass            http://gs_archive_servers$uri$is_args$args;
      proxy_read_timeout    900;
      proxy_connect_timeout 90;
      proxy_redirect        off;
      proxy_http_version    1.1;
      proxy_set_header      Connection "";
      proxy_set_header      X-Forwarded-Host $host:$server_port;
      proxy_set_header      X-Forwarded-For $proxy_add_x_forwarded_for;
      proxy_cache           google-storage;
      proxy_cache_valid     200 720h;
      proxy_cache_key       $request_method$uri$is_args$args;
    }
    # Rewrite rules converting devserver client requests to gs_cache.
    location @gs_cache {
      if ($arg_gs_bucket != "") {
        rewrite "^/static/(.+)" "/download/$arg_gs_bucket/$1?" last;
      }
      # The ending '?' erase any query string from the incoming request.
      rewrite "^/static/(tast/cros/.+)" "/download/chromiumos-test-assets-public/$1?" last;
      rewrite "^/static/(tast/.+)" "/download/chromeos-test-assets-private/$1?" last;
      rewrite "^/static/([^/]+-channel/.+)$" "/download/chromeos-releases/$1?" last;
      rewrite "^/static/([^/]+/[^/]+)/(autotest/packages)/(.*)" "/extract/chromeos-image-archive/$1/autotest_packages.tar?file=$2/$3?" last;
      rewrite "^/static/([^/]+/[^/]+/chromiumos_test_image)\.bin$" "/extract/chromeos-image-archive/$1.tar.xz?file=chromiumos_test_image.bin?" last;
      rewrite "^/static/([^/]+/[^/]+/recovery_image)\.bin$" "/extract/chromeos-image-archive/$1.tar.xz?file=recovery_image.bin?" last;
      rewrite "^/static/(.+)$" "/download/chromeos-image-archive/$1?" last;
    }
    # Some legacy RPCs in order to be backward compatible with devserver.
    location /check_health {
      default_type application/json;
      return 200 '{"disk_total_bytes_per_second": 0, "network_total_bytes_per_second": 0, "network_sent_bytes_per_second": 0, "apache_client_count": 0, "disk_write_bytes_per_second": 0, "cpu_percent": 0, "disk_read_bytes_per_second": 0, "gsutil_count": 0, "network_recv_bytes_per_second": 0, "free_disk": 5678, "au_process_count": 0, "staging_thread_count": 0, "telemetry_test_count": 0}';
    }
    location /stage {
      return 200 'Success';
    }
    location /is_staged {
      return 200 'True';
    }
    location = /download/chromeos-image-archive {
      return 400;
    }
    location = /static {
      alias /var/www/nginx_static;
      autoindex on;
    }
    location /static/ {
      alias /var/www/nginx_static/;
      try_files $uri @gs_cache;
    }
    location /setup_telemetry {
      add_header Cache-Control "no-store, no-cache";
      expires -1;
      proxy_http_version 1.1;
      proxy_pass http://gs_archive_servers$uri$is_args$args;
      proxy_set_header Connection "" ;
    }
    location /list_image_dir {
      return 200 'The /list_image_dir RPC is not supported by GS Cache. Usage is discouraged.';
    }
  }
}
`

// Non operational config templates.

var noOpKeepalivedTemplate = `vrrp_instance CacheServer {
  state BACKUP
  interface eno1
  virtual_router_id 51
  priority 150
  advert_int 1
  authentication {
        auth_type PASS
        auth_pass DUMMY_PASS
  }
  virtual_ipaddress {
        0.0.0.0
  }
}
`

var noOpNginxTemplate = `user www-data;
worker_processes auto;
pid /run/nginx.pid;
include /etc/nginx/modules-enabled/*.conf;

events {
  worker_connections 768;
  # multi_accept on;
}

http {
  ##
  # Basic Settings
  ##

  sendfile on;
  tcp_nopush on;
  types_hash_max_size 2048;
  # server_tokens off;

  # server_names_hash_bucket_size 64;
  # server_name_in_redirect off;

  include /etc/nginx/mime.types;
  default_type application/octet-stream;

  ##
  # SSL Settings
  ##

  ssl_protocols TLSv1 TLSv1.1 TLSv1.2 TLSv1.3; # Dropping SSLv3, ref: POODLE
  ssl_prefer_server_ciphers on;

  ##
  # Logging Settings
  ##

  access_log /var/log/nginx/access.log;
  error_log /var/log/nginx/error.log;

  ##
  # Gzip Settings
  ##

  gzip on;

  # gzip_vary on;
  # gzip_proxied any;
  # gzip_comp_level 6;
  # gzip_buffers 16 8k;
  # gzip_http_version 1.1;
  # gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;

  ##
  # Virtual Host Configs
  ##

  include /etc/nginx/conf.d/*.conf;
  include /etc/nginx/sites-enabled/*;
}

#mail {
  # # See sample authentication script at:
  # # http://wiki.nginx.org/ImapAuthenticateWithApachePhpScript
  #
  # # auth_http localhost/auth.php;
  # # pop3_capabilities "TOP" "USER";
  # # imap_capabilities "IMAP4rev1" "UIDPLUS";
  #
  #  server {
  #    listen     localhost:110;
  #    protocol   pop3;
  #    proxy      on;
  #  }
  #
  #  server {
  #    listen     localhost:143;
  #    protocol   imap;
  #    proxy      on;
  #  }
  # }
  
`
