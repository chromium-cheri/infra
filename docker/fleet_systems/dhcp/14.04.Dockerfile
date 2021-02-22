FROM ubuntu:14.04

ENV DEBIAN_FRONTEND noninteractive

RUN apt-get update
RUN apt-get dist-upgrade -y
RUN apt-get install -y isc-dhcp-server rsync

ADD dhcpd_test.sh /usr/local/bin/dhcpd_test.sh
RUN chmod a+x /usr/local/bin/dhcpd_test.sh

ADD dhcpd.conf.keys /etc/dhcp/dhcpd.conf.keys
RUN mkdir -p /tools/admin/etc
RUN chmod -R 777 /tools

RUN apt-get autoremove
RUN apt-get autoclean
RUN rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/* /var/cache/man \
    /usr/share/{doc,groff,info,lintian,linda,man}

ENTRYPOINT ["/usr/local/bin/dhcpd_test.sh"]
