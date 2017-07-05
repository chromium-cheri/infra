VERSIONURL := "https://findit-for-me.appspot.com/version?format=json"
INFRAPYTHON := "../../ENV/bin/python"
GAE_PY := "gae.py"
APPID := "findit-for-me"
MODULES := app.yaml waterfall-frontend.yaml waterfall-backend.yaml

help:
	@echo "To deploy a new version of findit at origin/master/HEAD use" \
	      "\`make clean && make deploy_prod\`"
	@echo "To migrate the traffic to the newly deployed version use " \
	      "\`make migrate\`"
	@echo "To revert to the previous version, use the command displayed " \
	      "by make when running the line above."
	@echo
	@echo "To deploy a new version of using commits that have not been " \
	      "landed use \`make deploy-dirty\` (PLEASE DON'T)"
	@echo
	@echo "To run tests use \`make test\`"
	@echo "To run findit locally use \`make run\`, if needed, run " \
	      "\`make polymer-install\` first."


deploy_prod: deploy update-cron update-queues update-dispatch update-indexes
	@echo "New version '$$(< $(TMPDIR)/currentlocal)' of Findit was " \
	      "deployed to $(APPID)."
	@echo
	@echo "Please force a re-run of a recent build failure on dashboard " \
	      "https://$$(< $(TMPDIR)/currentlocal)-dot-waterfall-frontend" \
	      "-dot-$(APPID).appspot.com/waterfall/list-analyses"
	@echo "ensure that the analysis is run in the new-version waterfall " \
	      "frontend & backend and gives correct results,"
	@echo "and then set the new version as default for three modules " \
	      "default, waterfall-frontend and waterfall-backend."
	@echo "You can do this by running \`make migrate\`"
	@echo
	@echo "If the release is for findit-for-me, please email " \
	      "chrome-findit with the following:"
	@echo "Subject: Release: findit-for-me updated to " \
	      "$$(< $(TMPDIR)/currentlocal)"
	@echo "Hi all,"
	@echo
	@echo "The app findit-for-me was updated from " \
	      "$$(< $(TMPDIR)/deployedversion) to $$(< $(TMPDIR)/currentlocal)"
	@echo "Changelogs: " \
	      "https://chromium.googlesource.com/infra/infra/+log/" \
	      "$$(< $(TMPDIR)/deployedhash)..$$(< $(TMPDIR)/currentlocalhash)" \
	      "/appengine/findit"
	@echo
	@echo "If your bug fixes/features are included in the release, " \
	      "please verify on ${app_id} and mark them as verified on " \
	      "http://crbug.com"
	@echo
	@echo "Thanks,"
	@echo "Released by $(USER)@"

##### App Engine ###
deploy: fetch-revisions latest-test polymer-check
	@set -e
	@if grep -q -v tainted $(TMPDIR)/currentlocal; then \
	  $(INFRAPYTHON) $(GAE_PY) upload -A $(APPID) $(MODULES) \
	else \
	  echo "Local commits are present, ensure you are in the master " \
	       "branch and reset it to $$(< $(TMPDIR)/currenttot)"; \
	  echo "To deploy this dirty version regardless, use the " \
	       "deploy-dirty target"; \
	fi

deploy-dirty: fetch-revisions latest-test polymer-check
	$(INFRAPYTHON) $(GAE_PY) upload -A $(APPID) $(MODULES)

migrate: $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion
	$(INFRAPYTHON) $(GAE_PY) switch -A $(APPID) \
	"$$(<$(TMPDIR)/currentlocal)";
	@echo "To revert to the previous version run the following command:"
	@echo "\`$(INFRAPYTHON) $(GAE_PY) switch -A $(APPID) " \
	"$$(< $(TMPDIR)/deployedversion)) \`"


##### Development ###
run:
	$(INFRAPYTHON) $(GAE_PY) devserver -- --storage_path $(TMPDIR)/findit \
	  dispatch.yaml $(MODULES)

##### Unit tests ###
test:
	@mkdir -p $(TMPDIR)/coverage
	$(INFRAPYTHON) ../../test.py test appengine/findit \
	  --html-report $(TMPDIR)/coverage

latest-test: update
	@mkdir -p $(TMPDIR)/coverage
	@$(INFRAPYTHON) ../../test.py test appengine/findit \
	  --html-report $(TMPDIR)/coverage



##### POLYMER ###
polymer-check: polymer-install
	@set -e
	@if [ ! -d third_party/bower_components ]; then \
	false; \
	fi

polymer-install: polymer-clean
ifndef NPM
	@echo "Please install npm with " \
	      "`sudo apt-get install nodejs-legacy npm`" && false
endif
ifndef BOWER
	npm install -g bower
endif
	cd third_party && bower install

polymer-clean:
	@-rm -rf third_party/bower_components



##### GIT ###
update:
	@git pull >> $(TMPDIR)/update.log 2>> $(TMPDIR)/update.log \
	  || echo "Git pull failed, check $(TMPDIR)/update.log"
	@gclient sync >> $(TMPDIR)/update.log 2>> $(TMPDIR)/update.log \
	  || echo "Gclient sync failed, check $(TMPDIR)/update.log"

fetch-revisions: $(TMPDIR)/currenttot $(TMPDIR)/currentlocal \
                 $(TMPDIR)/deployedversion

$(TMPDIR)/currenttot: update
	@git rev-parse --short origin/master > $(TMPDIR)/currenttot

$(TMPDIR)/currentlocal: update
	@$(INFRAPYTHON) $(GAE_PY) version > $(TMPDIR)/currentlocal
	@cat $(TMPDIR)/currentlocal | python -c \
	"import sys; v = sys.stdin.read(); print v.split('-')[:2][-1]" \
	> $(TMPDIR)/currentlocalhash

$(TMPDIR)/deployedversion:
	@curl -s $(VERSIONURL) | python -c \
	  "import json, sys; print json.load(sys.stdin)['version']" \
	  > $(TMPDIR)/deployedversion
	@cat $(TMPDIR)/deployedversion | python -c \
	"import sys; v = sys.stdin.read(); print v.split('-')[:2][-1]" \
	> $(TMPDIR)/deployedhash



##### HouseKeeping ###
clean: polymer-clean version-clean

version-clean:
	@-rm $(TMPDIR)/currenttot $(TMPDIR)/currentlocal \
	     $(TMPDIR)/deployedversion $(TMPDIR)/deployedhash \
	     $(TMPDIR)/currentlocalhash

NPM := $(shell command -v npm 2> /dev/null)
BOWER := $(shell command -v bower 2> /dev/null)
TMPDIR := $(shell mkdir -p .tmp 2> /dev/null && echo .tmp)
ifndef TMPDIR
TMPDIR :=  $(shell mktemp -d)
endif

.PHONY: deploy test polymer-install polymer-clean update clean \
        version-clean help deploy-dirty migrate latest-test deploy_prod
