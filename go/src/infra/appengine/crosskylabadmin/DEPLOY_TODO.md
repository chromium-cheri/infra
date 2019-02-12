* ~~Add DeployDut/RedeployDut/DeleteDut API~~
* Implement DeployDut without any DUT preparation
  * Add servo_port validation / inference
* Implement DeleteDut * Implement `skylab deploy` -- only for deploying new DUTs
* Implement `skylab deploy-delete`
* topic: RedeployDut
  * Implement RPC to get DUT inventory information
  * Implement RedeployDut
  * Implement `skylab redeploy` without any DUT preparation
* topic: DUT preparation
  * Implement lucifer support for DUT preparation (break into sub-tasks)
  * Implement argument forwarding in skylab_swarming_worker
