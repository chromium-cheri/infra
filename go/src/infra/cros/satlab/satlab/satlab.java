// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package distributed.satlab;

import com.google.common.base.Joiner;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

public class Main {

    private static final Logger LOGGER = LoggerFactory.getLogger(Main.class);

    public static void main(String... args) {
        LOGGER.info("Welcome to Satlab");
        if (args.length > 0) {
            LOGGER.debug("Deploying DUTs with args {}", Joiner.on(", ").join(args));
        }
        LOGGER.info("End of program");
    }

}