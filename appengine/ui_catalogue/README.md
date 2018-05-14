# Chrome UI Catalogue Viewer

This is the Chrome UI Catalogue Viewer, see [The Requirements Document](
https://docs.google.com/a/google.com/document/d/1Ki8yCzU4YG7jJ4LV-ofQ33W_05ZoqqNi994TiMJGN1M/edit?usp=sharing
) and [The Design Document](DESIGN.md). Note that this is still work in progress.

[TOC]

## Getting started

At the moment there are only two views, a summary view and a screenshot view.

When you open the page you will see an unfiltered view of all the screenshots.
Use the menus to select which screenshots are shown.

To see details of a screenshot click on the screenshot.

To compare two similar sets of screenshots (e.g. versions of the same
screenshots from two versions of Chrome):

* Duplicate the tab by right clicking on the tab strip and selecting duplicate.
* Modify the filters to create the second screenshot set.

## Building

To build the UI Catalogue from scratch (on Linux, not tested on other OSs):

* Checkout the UI Catalogue viewer from git and go into its workspace
  ```
  git clone rpc://team/clank-frontend/UiCatalogue
  cd UiCatalogue
  ```
* If you don't already have them installed, install [nodejs](https://nodejs.org)
and [npm](https://www.npmjs.com/) following
the instuctions in https://cloud.google.com/nodejs/docs/setup. Just doing
`sudo apt-get install nodejs` won't work, since it will install a version of
nodejs without npm.

* Install [bower](https://bower.io/):
  ```
  npm install -g bower
  ```
* Install the Polymer CLI:
  ```
  npm install -g polymer-cli
  ```
* Install the Polymer libraries using bower (the libraries are listed in
[bower.json](bower.json)):
  ```
  bower install
  ```
* Build the catalogue viewer:
  ```
  polymer build
  ```

## Running a locally built viewer
You can run a local Catalogue Viewer using pylib/local_server.py.

* Set up your python environment:
  * (Optionally) create a python
  [virtualenv](https://virtualenv.pypa.io/en/stable/) so that your python installs
  don't modify your normal python environment:
    ```
    pip install virtualenv
    virtualenv [new virtualenv directory]
    . [virtualenv directory]/bin/activate
    ```
  * Install the required Python components using pip:
    ```
    pip install -r local_ui_server.pip`
    ```

Having set up your python environment you can then run the UI Catalogue Viewer:

* You can use the UI Catalogue to view screenshots generated either by the bots or by a local test
run
  * To capture screenshots in a local test run run the instrumentation tests (or a selection of
  them) with the `--local-output` option. 

* If you created a virtualenv, start it using
  ```
  . [virtualenv directory]/bin/activate`
  ```
* Start the local server with the command:
  ```
  python pylib/local_server.py [screenshot description url]
  ```
  The `screenshot description url` is either the "ui screenshots" link output by the 
  chrome_public_test_apk step on the bots, or that printed at the end of a local run of the
  instrumention tests.

   * This will open http://localhost:8080 in your default browser, and give you a
view of the screenshots.

## Packaging the local viewer into a single file

The locally runnable version of the viewer can be packaged into a single file for distribution using
[PyInstaller](http://www.pyinstaller.org/)

* Build as above

* Install pyinstaller:
  ```
  pip install pyinstaller

  ```
* Create an installer directory below within to level of your workspace, and go into it
  ``` 
  mkdir pyinstall
  cd pyinstall
  ```
* Run pyinstaller to create a one file bundled executable
  ```
  pyinstaller -F -p ../pylib --add-data '../build/es5-bundled/:build/es5-bundled' ../pylib/local_server.py
  ```
  
This will create the executable file `dist/local_server` containing everything needed to run the
viewer. To run it, simply run this file from the command line. The file can be copied to other
locations and will still work.


