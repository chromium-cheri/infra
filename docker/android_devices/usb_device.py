import os
import sys
import libusb1
import usb1


def get_all_devices():
  ctx = usb1.USBContext()
  return [USBDevice(d) for d in ctx.getDeviceList(skip_on_error=True)]


class USBDevice(object):
  def __init__(self, libusb_device):
    self._libusb_device = libusb_device
    self.product = hex(libusb_device.getProductID())[2:]
    self.vendor = hex(libusb_device.getVendorID())[2:]
    self.port_list = libusb_device.getPortNumberList()
    self.port = libusb_device.getPortNumber()
    self.bus = libusb_device.getBusNumber()
    self.dev = libusb_device.getDeviceAddress()
    self.physical_port = None
    self._serial = None

  @property
  def serial(self):
    if not self._serial:
      try:
        self._serial = self._libusb_device.getSerialNumber()
      except usb1.USBErrorAccess:
        self._serial = None
    return self._serial

  @property
  def interfaces(self):
    for setting in self._libusb_device.iterSettings():
      yield (setting.getClass(), setting.getSubClass(), setting.getProtocol())


