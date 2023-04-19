#with open("generated_add_file.csv", "w") as f:
#  f.write('name,zone,rack,model,board,assettype,tags\n')
#  for i in range(21, 101):
#    f.write('fake-vm-asset'+str(i)+',chromeos6,chromeos6-vm-rack,betty,betty,dut,\n')


with open("generated_add_dut.csv", "w") as f:
  f.write('name,asset,model,board,servo_host,servo_port,servo_serial,servo_setup,rpm_host,rpm_outlet,pools\n')

  template = 'fake-vm-dut%d,fake-vm-asset%d,betty,betty,fake_vm_dut%d-servo,,,,,,vm_pool\n'
  for i in range(22, 101):
    f.write(template % (i, i, i))
