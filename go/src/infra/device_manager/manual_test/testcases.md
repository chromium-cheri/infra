# Manual Test Cases for Device Leasing

This document outlines manual test cases for the device leasing script
`main.go`. The script first cleans up any old leases for a DUT, then leases it,
lists the lease, and finally releases it.

## How to Run

```bash
go run main.go --dut-id=<your-dut-id>
```

By default, this script tests against the dev/staging instance of the Device
Manager.

---

### Lease with Payload Extension

**Description:** Verifies a user payload added during a lease extension is
persisted after release.
**Steps:**

1.  Lease a device without a `user_payload`.
2.  Call `ExtendLease`, adding a `user_payload`.
3.  Release the device.
4.  Call `ListDeviceLeases` to retrieve historical records.

**Expected Result:** The final lease record should contain the `user_payload`
added during the extension.

### Lease w/ Payload and Extend with New Payload

**Description:** Verifies an existing user payload can be updated during a lease
extension.
**Steps:**

1.  Lease a device with an initial `user_payload`.
2.  Call `ExtendLease` with a new `user_payload`.
3.  Release the device.
4.  Call `ListDeviceLeases` to retrieve historical records.

**Expected Result:** The final lease record should contain the new, updated
`user_payload`.

### List Leases Pagination and Ordering

**Description:** Verifies that `ListDeviceLeases` paginates correctly and
orders records by lease time descending.
**Steps:**

1.  Lease and release a device 10 times to create a history.
2.  Call `ListDeviceLeases` with a small `page_size` (e.g., 3).
3.  Use the `page_token` from the response to fetch subsequent pages until all
    records are retrieved.

**Expected Result:** All lease records are returned across the pages, and the
combined list is ordered by `leased_time` in descending order.

---

## AI Agent Instructions

When modifying any Go code files inside the `manual_test` directory as part of
your automated process, please add the following comment immediately after the
license header:

```
// It is recommended to use an AI agent to maintain this file.
```

When generating Go code for manual tests, please adhere to the following guidelines:
*   **Log Descriptive Test Case Names:** Before executing a test case, log a clear and descriptive name for it. This helps in identifying which test is running.
*   **Log Test Case Results:** After each test case completes, log whether it passed or failed. Include any relevant output or error messages to aid in debugging.
---