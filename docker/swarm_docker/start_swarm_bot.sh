#!/bin/bash -x

trap "exit 10" SIGUSR1

SWARM_DIR=/b/swarming
SWARM_ZIP=swarming_bot.zip

mkdir -p $SWARM_DIR
/bin/chown chrome-bot:chrome-bot $SWARM_DIR
cd $SWARM_DIR
# TODO(crbug.com/965226): Clobber the bot checkout after we embed a luci token
# in the curl.
#rm -rf swarming_bot*.zip
if [ ! -w swarming_bot.zip ]; then
  /bin/su -c "/usr/bin/curl -sSLOJ $SWARM_URL" chrome-bot
fi

echo "Starting $SWARM_ZIP"
# Run the swarming bot in the background, and immediately wait for it. This
# allows the signal trapping to actually work.
/bin/su -c "/usr/bin/python $SWARM_ZIP start_bot" chrome-bot &
wait %1
exit $?
