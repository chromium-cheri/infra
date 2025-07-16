# Gemini Code Assist - LUCI Fleet UI Subproject Context

This document provides context for the LUCI Fleet Console subproject to AI code assistants like Gemini.

This is the backend of the fleet console.

The frontend is located at the path below.

- ../../go.chromium.org/luci/milo/ui/src/fleet

Here is a sample CL that adds a new command to console admin. You should do something like this if you want to add a command to console admin.

```
commit b50434a386a6e6d1011600015cc2ee2ff70c6c72
Author: Gregory NISBET <gregorynisbet@google.com>
Date:   Thu Feb 20 09:06:14 2025 -0800

    [console] Add command line tool with direct querying of device manager.
    
    Subsequent CLs will hit our DB.
    
    BUG=371009198
    
    Change-Id: I35e9d9b06019408a8173014e116683e11ab31502
    Reviewed-on: https://chromium-review.googlesource.com/c/infra/infra/+/6284223
    Commit-Queue: Gregory Nisbet <gregorynisbet@google.com>
    Reviewed-by: Pietro Scuttari <pietroscutta@google.com>
    Auto-Submit: Gregory Nisbet <gregorynisbet@google.com>
    Cr-Commit-Position: refs/heads/main@{#71708}

diff --git a/go/src/infra/fleetconsole/cmd/consoleadmin/clilib/clilib.go b/go/src/infra/fleetconsole/cmd/consoleadmin/clilib/clilib.go
index ff29ee321a..5b18abfde6 100644
--- a/go/src/infra/fleetconsole/cmd/consoleadmin/clilib/clilib.go
+++ b/go/src/infra/fleetconsole/cmd/consoleadmin/clilib/clilib.go
@@ -36,6 +36,7 @@ func Application(ctxFuncs ...func(context.Context) context.Context) *cli.Applica
 			commands.PingDeviceManagerCommand,
 			commands.PingUFSCommand,
 			commands.ListDevicesCommand,
+			commands.GetDeviceCommand,
 			commands.RepopulateCacheCommand,
 			commands.PingDBCommand,
 			commands.PingUICommand,
diff --git a/go/src/infra/fleetconsole/internal/commands/get_device.go b/go/src/infra/fleetconsole/internal/commands/get_device.go
new file mode 100644
index 0000000000..bcbeca12c0
--- /dev/null
+++ b/go/src/infra/fleetconsole/internal/commands/get_device.go
@@ -0,0 +1,73 @@
+// Copyright 2025 The Chromium Authors
+// Use of this source code is governed by a BSD-style license that can be
+// found in the LICENSE file.
+
+package commands
+
+import (
+	"context"
+	"fmt"
+
+	"github.com/maruel/subcommands"
+
+	"go.chromium.org/chromiumos/config/go/test/api"
+	"go.chromium.org/luci/common/cli"
+	"go.chromium.org/luci/common/errors"
+
+	"infra/fleetconsole/internal/devicemanagerclient"
+	"infra/fleetconsole/internal/site"
+)
+
+var GetDeviceCommand *subcommands.Command = &subcommands.Command{
+	UsageLine: "get-device [options...]",
+	ShortDesc: "",
+	LongDesc:  "",
+	CommandRun: func() subcommands.CommandRun {
+		c := &getDeviceCommand{}
+		c.Init()
+		c.Flags.StringVar(&c.name, "name", "", "name of the device to ping")
+		c.Flags.StringVar(&c.mode, "mode", "default", `how to ping DM {"default", "direct"}`)
+		return c
+	},
+}
+
+type getDeviceCommand struct {
+	site.Subcommand
+
+	name string
+
+	// Possible modes are:
+	// 1) "default"   <- default, through console server.
+	// 2) "direct"    <- ping DM without an intermediary.
+	mode string
+}
+
+// Run is the main entrypoint to the ping.
+func (c *getDeviceCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
+	ctx := cli.GetContext(a, c, env)
+	err := c.innerRun(ctx, a, args, env)
+	return c.Done(ctx, err)
+}
+
+func (c *getDeviceCommand) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
+	switch c.mode {
+	case "default":
+		return errors.New("not implemented")
+	case "direct":
+		client, err := dmClient(ctx, devicemanagerclient.DMProdURL, c.AuthFlags)
+		if err != nil {
+			return errors.Annotate(err, "ping (direct)").Err()
+		}
+
+		resp, err := client.GetDevice(ctx, &api.GetDeviceRequest{
+			Name: c.name,
+		})
+		if err != nil {
+			return err
+		}
+
+		showProto(a.GetOut(), resp)
+		return nil
+	}
+	return fmt.Errorf("bad mode %q", c.mode)
+}
```
