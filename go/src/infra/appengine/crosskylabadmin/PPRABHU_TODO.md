* ~~Add DeployDut/RedeployDut/DeleteDut API~~
* ~~Implement DeleteDut~~
* ~~Implement DeployDut, RedeployDUT without any DUT preparation~~
  * ~~Add servo_port validation / inference~~
* ~~topic: RedeployDut~~
  * ~~Implement RPC to get DUT inventory information~~
* ~~topic: DUT preparation~~
  * ~~Implement lucifer support for DUT preparation.~~
    * ~~Autotest `deployment/prepare`~~
      * ~~Add `-results-dir`; redirect logs, autotest trash.~~
      * ~~Drop `-build`, read from stable_images.~~
      * ~~Drop all DUT information flags, replace with `-hostinfo-subdir`~~
    * ~~Add `lucifer deploytask` without arguments. Simply runs repair.~~
    * ~~Implement deploy actions.~~
  * ~~Implement argument forwarding in skylab_swarming_worker~~
  * ~~Update crosskylabadmin to use deploytask.~~
* topic: tool
  * ~~Implement `skylab add-dut`.~~
  * ~~Implement `skylab update-dut`.~~
    * ~~Let users iterate on inventory data on errors.~~
  * ~~Implement `skylab remove-dut -delete`~~
* ~~topic: ensure deploy task runs after inventory update~~
  * ~~Add a field to GetDutInfo rpc for update time.~~
  * ~~Add an arg to skylab_swarming_worker to wait till inventory is past XXX time
    before continuing~~
  * ~~Use that flag for repair / deploy Skylab task.~~


## Tech debt list

* topic: fake gitstore
  * Update gitstore test to actually test gerrit CLs to ensure correct data
    update.
  * Add a hook in inventory.ServerImpl for a gitstore.InventoryStore
  * Add a unittested fakes.InventoryStore that works with inventory.Lab etc.
  * Add methods to work with test structs []testInventoryDut etc with
    fakes.InventoryStore (instead of fakes.GitilesClient, fakes.GerritClient
  * Add a fakes.GitStore to the test context on a rolling basis, updating tests
    in batches
  * Finally, drop fakes.GitilesClient fakes.GerritClient usage from inventory
    tests.
  * See if fakes.GitilesClient and fakes.GerritClient can be simplified, now
    that the only use is in testing gitstore.InventoryStore
* topic: Split inventory implementation
  * reduce boilerplate: Pull out a common helper to initialize all clients
  * split into various Impl packages that are contained inside
    inventory.ServerImpl
* topic: test fixture
  * Pull out a common testing package, move fakes to testing/fakes
  * Pull out a common package testing/fixture that can be used across all tests.

* topic: `skylab deploy`
  * Truly tail logdog logs instead of just printing "waiting... for deployment"
  * userinput:
    * create an interface to be passed in.
      * pass in a function to vet and report errors
      * pass in prompt via this interface, so that we don't pass Application
        around.
  * return error reason to `skylab add-dut` and `skylab update-dut`
