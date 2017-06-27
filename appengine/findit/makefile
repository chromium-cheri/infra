VERSIONURL := "https://findit-for-me.appspot.com/version?format=json"
INFRAPYTHON := "../../ENV/bin/python"
APPCFG := "../../../google_appengine/appcfg.py"
DEVSERVER := "../../../google_appengine/dev_appserver.py"
APPID := "findit-for-me"
MODULES := app.yaml waterfall-frontend.yaml waterfall-backend.yaml

default:
	@echo "To deploy a new version of findit at origin/master/HEAD use" \
	      "\`make clean && make full-release\`"
	@echo "To migrate the traffic to the newly deployed version use " \
	      "\`make migrate\`"
	@echo "To revert to the previous version, use the command displayed " \
	      "by make when running the line above."
	@echo
	@echo "To deploy a new version of using commits that have not been " \
	      "landed use \`make deploy-dirty\` (PLEASE DON'T)"
	@echo
	@echo "To run unittests use \`make unittests\`"
	@echo "To run findit locally use \`make run\`, if needed, run " \
	      "\`make polymer-install\` first."


full-release: deploy update-cron update-queues update-dispatch update-indexes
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
	      "$$(< $(TMPDIR)/deployedversion)..$$(< $(TMPDIR)/currentlocal)" \
	      "/appengine/findit"
	@echo
	@echo "If your bug fixes/features are included in the release, " \
	      "please verify on ${app_id} and mark them as verified on " \
	      "http://crbug.com"
	@echo
	@echo "Thanks,"
	@echo "Released by $(USER)@"

##### App Engine ###
update-cron: $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion deploy
	@if [ -z $$(git diff $$(< $(TMPDIR)/currentlocal) \
	         $$(< $(TMPDIR)/deployedversion) cron.yaml)]; then \
	  $(INFRAPYTHON) $(APPCFG) update_cron -A $(APPID) .; \
	fi

update-queues: $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion deploy
	@if [ -z $$(git diff $$(< $(TMPDIR)/currentlocal) \
	         $$(< $(TMPDIR)/deployedversion) queue.yaml)]; then \
	  $(INFRAPYTHON) $(APPCFG) update_queues -A $(APPID) .; \
	fi

update-dispatch: $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion deploy
	@if [ -z $$(git diff $$(< $(TMPDIR)/currentlocal) \
	         $$(< $(TMPDIR)/deployedversion) dispatch.yaml)]; then \
	  $(INFRAPYTHON) $(APPCFG) update_dispatch -A $(APPID) .; \
	fi

update-indexes: $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion deploy
	@if [ -z $$(git diff $$(< $(TMPDIR)/currentlocal) \
	         $$(< $(TMPDIR)/deployedversion) index.yaml)]; then \
	  $(INFRAPYTHON) $(APPCFG) update_indexes -A $(APPID) .; \
	fi


deploy: fetch-revisions latest-unittests polymer-check
	@set -e
	@if cmp -s $(TMPDIR)/currentlocal $(TMPDIR)/currenttot; then \
	  $(INFRAPYTHON) $(APPCFG) update -A $(APPID) $(MODULES) \
	    --version "$$(<$(TMPDIR)/currentlocal)"; \
	else \
	  echo "Local commits are present, ensure you are in the master " \
	       "branch and reset it to $$(< $(TMPDIR)/currenttot)"; \
	  echo "To deploy this dirty version regardless, use the " \
	       "deploy-dirty target"; \
	fi

deploy-dirty: fetch-revisions latest-unittests polymer-check
	$(INFRAPYTHON) $(APPCFG) update -A $(APPID) $(MODULES) \
	  --version "$$(< $(TMPDIR)/currentlocal)-dirty-$(USER)";

migrate: $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion
	$(INFRAPYTHON) $(APPCFG) migrate_traffic -A $(APPID) $(MODULES) \
	  --version "$$(<$(TMPDIR)/currentlocal)";
	@echo "To revert to the previous version run the following command:"
	@echo "\`$(INFRAPYTHON) $(APPCFG) migrate_traffic -A $(APPID) " \
	      "$(MODULES) --version $$(< $(TMPDIR)/deployedversion)) \`"


##### Development ###
run:
	$(INFRAPYTHON) $(DEVSERVER) --storage_path $(TMPDIR)/findit \
	  dispatch.yaml $(MODULES)

##### Unit tests ###
unittests:
	@mkdir -p $(TMPDIR)/coverage
	$(INFRAPYTHON) ../../test.py test appengine/findit \
	  --html-report $(TMPDIR)/coverage

latest-unittests: update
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

fetch-revisions: $(TMPDIR)/uncomitted $(TMPDIR)/currenttot \
                 $(TMPDIR)/currentlocal $(TMPDIR)/deployedversion

$(TMPDIR)/uncomitted: update
	@-git status --porcelain|grep -v makefile|grep -v \
	  appengine/findit/util_scripts > $(TMPDIR)/uncomitted

$(TMPDIR)/currenttot: update
	@git rev-parse --short origin/master > $(TMPDIR)/currenttot

$(TMPDIR)/currentlocal: update
	@git rev-parse --short HEAD > $(TMPDIR)/currentlocal

$(TMPDIR)/deployedversion:
	@curl -s $(VERSIONURL) | python -c \
	  "import json, sys; print json.load(sys.stdin)['version']" \
	  > $(TMPDIR)/deployedversion


##### HouseKeeping ###
clean: polymer-clean version-clean

version-clean:
	@-rm $(TMPDIR)/uncomitted $(TMPDIR)/currenttot $(TMPDIR)/currentlocal \
	     $(TMPDIR)/deployedversion

NPM := $(shell command -v npm 2> /dev/null)
BOWER := $(shell command -v bower 2> /dev/null)
TMPDIR := $(shell mkdir -p .tmp 2> /dev/null && echo .tmp)
ifndef TMPDIR
TMPDIR :=  $(shell mktemp -d)
endif

.PHONY: deploy unittests polymer-install polymer-clean update uncomitted clean \
        version-clean help deploy-dirty migrate latest-unittests full-release \
	update-dispatch update-queues update-indexes update-cron
