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

* topic: `skylab add-dut`, `skylab update-dut`
  * Truly tail logdog logs instead of just printing "waiting... for deployment"
  * userinput:
    * create an interface to be passed in.
      * pass in a function to vet and report errors
      * pass in prompt via this interface, so that we don't pass Application
        around.
  * log detailed error in crosskylabadmin
  * return error reason to `skylab add-dut` and `skylab update-dut`
  * `add-dut` should mark the newly added DUT with a special needs_deploy label
    so that a failed DUT provision doesn't add an incomplete bot
