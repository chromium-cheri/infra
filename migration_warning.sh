#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


YELLOW='\033[0;33m'
NC='\033[0m' # No Color
echo -e "${YELLOW}[WARNING] ACTION REQUIRED ${NC}"
echo "You are using an old infra gclient checkout."
echo "Migrate your checkout to infra_superproject by following directions at:"
echo -e "go/infra_superproject_migration"
echo -e  "${YELLOW}Migration deadline May 12th, 2023${NC}"
