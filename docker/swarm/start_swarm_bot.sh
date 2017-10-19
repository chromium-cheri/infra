#!/bin/bash -x

trap "exit 10" SIGUSR1

SWARM_DIR=/b/swarming
SWARM_ZIP=swarming_bot.zip

mkdir -p $SWARM_DIR
/bin/chown chrome-bot:chrome-bot $SWARM_DIR
cd $SWARM_DIR
rm -rf swarming_bot*.zip
/bin/su -c "/usr/bin/curl -sSLOJ $SWARM_URL" chrome-bot

# Redirect GCE metadata host to non-existant IP address. This prevents swarming
# from using GCE-assigned hostname from being used and bot registers with the
# hostname specified by Docker run command.
echo -e '240.0.0.0\tmetadata.google.internal' >> /etc/hosts

echo "Starting $SWARM_ZIP"
# Run the swarming bot in the background, and immediately wait for it. This
# allows the signal trapping to actually work.
/bin/su -c "/usr/bin/python $SWARM_ZIP start_bot" chrome-bot &
wait %1
exit $?
