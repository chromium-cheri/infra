// Copyright 2019 The Chromium Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sql

// Status is an SQL operation's status.
type Status int

const (
	Done    Status = iota // The operation completed successfully.
	None                  // The operation was not requested.
	Pending               // The operation has been requested, but has not yet stated.
	Running               // The operation is still running.
	Unknown               // The status of the operation is unknown.
)

var statuses = map[string]Status{
	"DONE":    Done,
	"NONE":    None,
	"PENDING": Pending,
	"RUNNING": Running,
	"UNKNOWN": Unknown,
}
