// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * The triggering device that led you to work on this repair. RepairTarget type
 * enum implemented based on
 * go/src/infra/libs/cros/lab_inventory/protos/repair_record.proto
 */
export enum RepairTargetType {
  TYPE_DUT,
  TYPE_LABSTATION,
  TYPE_SERVO,
}

/**
 * State for tracking manual repair progress. Repair state enum implemented
 * based on go/src/infra/libs/cros/lab_inventory/protos/repair_record.proto
 */
export enum RepairState {
  STATE_INVALID,
  STATE_NOT_STARTED,
  STATE_IN_PROGRESS,
  STATE_COMPLETED,
}

/**
 * Interface for a Checkbox actions configuration object.
 */
export interface CheckboxActionsConfig {
  // Name of field as created in the state.
  stateName: string;
  // Map of actions to be included in the dropdown.
  actionList: Map<string, {[key: string]: any}>;
}

/**
 * Checkbox related Enums implemented based on
 * go/src/infra/libs/cros/lab_inventory/protos/repair_record.proto
 */
export enum CableRepairAction {
  CABLE_NA,
  CABLE_SERVO_HOST_SERVO,
  CABLE_SERVO_DUT,
  CABLE_SERVO_SERVO_MICRO,
  CABLE_OTHER,
}

export enum DutRepairAction {
  DUT_NA,
  DUT_REIMAGE_DEV,
  DUT_REIMAGE_PROD,
  DUT_POWER_CYCLE_DUT,
  DUT_REBOOT_EC,
  DUT_NOT_PRESENT,
  DUT_REFLASH,
  DUT_REPLACE,
  DUT_OTHER,
}

export const CHECKBOX_ACTIONS = Object.freeze({
  cableRepairActions: {
    stateName: 'cableRepairActions',
    actionList: new Map([
      [
        'Servo Host to Servo',
        {enumVal: CableRepairAction.CABLE_SERVO_HOST_SERVO, timeVal: 5},
      ],
      [
        'Servo to DUT',
        {enumVal: CableRepairAction.CABLE_SERVO_DUT, timeVal: 5},
      ],
      [
        'Servo to servo_micro',
        {enumVal: CableRepairAction.CABLE_SERVO_SERVO_MICRO, timeVal: 5},
      ],
      [
        'Other',
        {enumVal: CableRepairAction.CABLE_OTHER, timeVal: 0},
      ],
    ]),
  },
  dutRepairActions: {
    stateName: 'dutRepairActions',
    actionList: new Map([
      [
        'Reimaged to DEV mode',
        {enumVal: DutRepairAction.DUT_REIMAGE_DEV, timeVal: 8},
      ],
      [
        'Reimaged to PROD mode',
        {enumVal: DutRepairAction.DUT_REIMAGE_PROD, timeVal: 8},
      ],
      [
        'Power Cycled on DUT side',
        {enumVal: DutRepairAction.DUT_POWER_CYCLE_DUT, timeVal: 1},
      ],
      [
        'Rebooted by reset EC (F3+PWR button)',
        {enumVal: DutRepairAction.DUT_REBOOT_EC, timeVal: 1},
      ],
      [
        'Reflashed Firmware',
        {enumVal: DutRepairAction.DUT_REFLASH, timeVal: 5},
      ],
      [
        'Replaced Hardware',
        {enumVal: DutRepairAction.DUT_REPLACE, timeVal: 15},
      ],
      [
        'Not present',
        {enumVal: DutRepairAction.DUT_NOT_PRESENT, timeVal: 0},
      ],
      [
        'Other',
        {enumVal: DutRepairAction.DUT_OTHER, timeVal: 0},
      ],
    ]),
  },
})

/**
 * Interface for a dropdown actions configuration object.
 */
export interface DropdownActionsConfig {
  // Name of the component the dropdown will be for.
  componentName: string;
  // Name of field as created in the state.
  stateName: string;
  // Array of actions to be included in the dropdown.
  actionList: Map<string, {[key: string]: any}>;
  // (Optional) Persistent helper text for dropdown.
  helperText?: string;
}

/**
 * Dropdown related Enums implemented based on
 * go/src/infra/libs/cros/lab_inventory/protos/repair_record.proto
 */
export enum LabstationRepairAction {
  LABSTATION_NA,
  LABSTATION_POWER_CYCLE,
  LABSTATION_REIMAGE,
  LABSTATION_UPDATE_CONFIG,
  LABSTATION_REPLACE,
  LABSTATION_OTHER,
  LABSTATION_FLASH,
}

export enum ServoRepairAction {
  SERVO_NA,
  SERVO_POWER_CYCLE,
  SERVO_REPLUG_USB_TO_DUT,
  SERVO_REPLUG_TO_SERVO_HOST,
  SERVO_UPDATE_CONFIG,
  SERVO_REPLACE,
  SERVO_OTHER,
}

export enum YoshiRepairAction {
  YOSHI_NA,
  YOSHI_REPLUG_ON_DUT,
  YOSHI_REPLUG_TO_SERVO,
  YOSHI_REPLACE,
  YOSHI_OTHER,
}

export enum ChargerRepairAction {
  CHARGER_NA,
  CHARGER_REPLUG,
  CHARGER_REPLACE,
  CHARGER_OTHER,
}

export enum UsbStickRepairAction {
  USB_STICK_NA,
  USB_STICK_REPLUG,
  USB_STICK_REPLACE,
  USB_STICK_MISSED,
  USB_STICK_OTHER,
}

export enum RpmRepairAction {
  RPM_NA,
  RPM_UPDATE_DHCP,
  RPM_UPDATE_DUT_CONFIG,
  RPM_REPLACE,
  RPM_OTHER,
}

export const DROPDOWN_ACTIONS = Object.freeze({
  labstationRepairActions: {
    componentName: 'Labstation',
    stateName: 'labstationRepairActions',
    actionList: new Map([
      [
        'N/A',
        {enumVal: LabstationRepairAction.LABSTATION_NA, timeVal: 0},
      ],
      [
        'Flash Firmware',
        {enumVal: LabstationRepairAction.LABSTATION_FLASH, timeVal: 3},
      ],
      [
        'Power Cycled',
        {enumVal: LabstationRepairAction.LABSTATION_POWER_CYCLE, timeVal: 1},
      ],
      [
        'Reimaged',
        {enumVal: LabstationRepairAction.LABSTATION_REIMAGE, timeVal: 7},
      ],
      [
        'Replaced Hardware',
        {enumVal: LabstationRepairAction.LABSTATION_REPLACE, timeVal: 15},
      ],
      [
        'Updated Config',
        {enumVal: LabstationRepairAction.LABSTATION_UPDATE_CONFIG, timeVal: 5},
      ],
      [
        'Other',
        {enumVal: LabstationRepairAction.LABSTATION_OTHER, timeVal: 0},
      ],
    ]),
  },
  servoRepairActions: {
    componentName: 'Servo',
    stateName: 'servoRepairActions',
    actionList: new Map([
      [
        'N/A',
        {enumVal: ServoRepairAction.SERVO_NA, timeVal: 0},
      ],
      [
        'Power Cycled',
        {enumVal: ServoRepairAction.SERVO_POWER_CYCLE, timeVal: 1},
      ],
      [
        'Replaced Hardware',
        {enumVal: ServoRepairAction.SERVO_REPLACE, timeVal: 10},
      ],
      [
        'Replugged to Servo',
        {enumVal: ServoRepairAction.SERVO_REPLUG_TO_SERVO_HOST, timeVal: 1},
      ],
      [
        'Replugged USB to DUT',
        {enumVal: ServoRepairAction.SERVO_REPLUG_USB_TO_DUT, timeVal: 1},
      ],
      [
        'Updated Config',
        {enumVal: ServoRepairAction.SERVO_UPDATE_CONFIG, timeVal: 5},
      ],
      [
        'Other',
        {enumVal: ServoRepairAction.SERVO_OTHER, timeVal: 0},
      ],
    ]),
    helperText: 'servo_v4 or servo_v3',
  },
  yoshiRepairActions: {
    componentName: 'Yoshi Cable',
    stateName: 'yoshiRepairActions',
    actionList: new Map([
      [
        'N/A',
        {enumVal: YoshiRepairAction.YOSHI_NA, timeVal: 0},
      ],
      [
        'Replaced Yoshi Cable',
        {enumVal: YoshiRepairAction.YOSHI_REPLACE, timeVal: 5},
      ],
      [
        'Replugged on DUT Side',
        {enumVal: YoshiRepairAction.YOSHI_REPLUG_ON_DUT, timeVal: 5},
      ],
      [
        'Replugged to Servo',
        {enumVal: YoshiRepairAction.YOSHI_REPLUG_TO_SERVO, timeVal: 1},
      ],
      [
        'Other',
        {enumVal: YoshiRepairAction.YOSHI_OTHER, timeVal: 0},
      ],
    ]),
    helperText: 'ribbon or servo_micro',
  },
  chargerRepairActions: {
    componentName: 'Charger',
    stateName: 'chargerRepairActions',
    actionList: new Map([
      [
        'N/A',
        {enumVal: ChargerRepairAction.CHARGER_NA, timeVal: 0},
      ],
      [
        'Replaced',
        {enumVal: ChargerRepairAction.CHARGER_REPLACE, timeVal: 1},
      ],
      [
        'Replugged',
        {enumVal: ChargerRepairAction.CHARGER_REPLUG, timeVal: 1},
      ],
      [
        'Other',
        {enumVal: ChargerRepairAction.CHARGER_OTHER, timeVal: 0},
      ],
    ]),
  },
  usbStickRepairActions: {
    componentName: 'USB Stick',
    stateName: 'usbStickRepairActions',
    actionList: new Map([
      [
        'N/A',
        {enumVal: UsbStickRepairAction.USB_STICK_NA, timeVal: 0},
      ],
      [
        'Missing',
        {enumVal: UsbStickRepairAction.USB_STICK_MISSED, timeVal: 0},
      ],
      [
        'Replaced',
        {enumVal: UsbStickRepairAction.USB_STICK_REPLACE, timeVal: 1},
      ],
      [
        'Replugged',
        {enumVal: UsbStickRepairAction.USB_STICK_REPLUG, timeVal: 1},
      ],
      [
        'Other',
        {enumVal: UsbStickRepairAction.USB_STICK_OTHER, timeVal: 0},
      ],
    ]),
  },
  rpmRepairActions: {
    componentName: 'RPM',
    stateName: 'rpmRepairActions',
    actionList: new Map([
      [
        'N/A',
        {enumVal: RpmRepairAction.RPM_NA, timeVal: 0},
      ],
      [
        'Updated DHCP',
        {enumVal: RpmRepairAction.RPM_UPDATE_DHCP, timeVal: 5},
      ],
      [
        'Updated in DUT Config',
        {enumVal: RpmRepairAction.RPM_UPDATE_DUT_CONFIG, timeVal: 5},
      ],
      [
        'Replaced Hardware',
        {enumVal: RpmRepairAction.RPM_REPLACE, timeVal: 60},
      ],
      [
        'Other',
        {enumVal: RpmRepairAction.RPM_OTHER, timeVal: 0},
      ],
    ]),
  },
})
