// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package frontend

import (
	"context"
	"database/sql"

	_ "github.com/go-sql-driver/mysql"

	"go.chromium.org/luci/common/logging"
)

func testDB(ctx context.Context) {
	db, err := sql.Open("mysql", "user@cloudsql(google.com:chromeos-lab:us-central1:tko-ro)/chromeos_autotest_db")
	if err != nil {
		logging.Errorf(ctx, "Failed to connect to DB %v", err)
	}
	rows, err := db.Query("show tables")
        if err != nil {
                logging.Errorf(ctx, "Could not query db: %v", err)
        }
        defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			logging.Errorf(ctx, "Could not scan rows: %v", err)
			continue
		}
		logging.Debugf(ctx, "table: %s", tableName)
	}
	if err := rows.Err(); err != nil {
		logging.Errorf(ctx, "Row error: %v", err)
	}
}
