#!/bin/bash
set -e
unzip updater.zip 'updater/ChromiumUpdater.app/*'
mv updater/ChromiumUpdater.app $1
