* ~~Add DeployDut/RedeployDut/DeleteDut API~~
* ~~Implement DeleteDut~~
* Implement DeployDut, RedeployDUT without any DUT preparation
  * Add servo_port validation / inference
  * Add an inventory field for deployment ID, target tasks using that value.
* topic: RedeployDut
  * ~~Implement RPC to get DUT inventory information~~
* topic: DUT preparation
  * Implement lucifer support for DUT preparation (break into sub-tasks)
  * Implement argument forwarding in skylab_swarming_worker
* topic: tool
  * Implement `skylab add-dut` and `skylab update-dut`
  * ~~Implement `skylab remove-dut -delete`~~
