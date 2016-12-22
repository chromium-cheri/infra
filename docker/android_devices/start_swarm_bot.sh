#!/bin/bash

SWARM_DIR=/b/swarm_slave
SWARM_URL="https://chromium-swarm-dev.appspot.com/bot_code"
SWARM_ZIP=swarming_bot.zip

/bin/chown chrome-bot:chrome-bot $SWARM_DIR
cd $SWARM_DIR
/bin/su -c "/usr/bin/curl -sSLOJ $SWARM_URL" chrome-bot

echo "Starting $SWARM_ZIP"
exec su -c \
    "/usr/bin/python $SWARM_ZIP start_bot" chrome-bot
