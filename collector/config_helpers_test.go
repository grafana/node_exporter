// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package collector

import (
	"strings"

	"github.com/alecthomas/kingpin/v2"
)

// testConfig holds the collector configuration used by the tests. It starts
// with the flag defaults; tests change its fields the way they used to change
// the global flag values.
var testConfig = newTestConfig()

func newTestConfig() *NodeCollectorConfig {
	a := kingpin.New("test", "")
	config := AddFlags(a)
	if _, err := a.Parse(nil); err != nil {
		panic(err)
	}
	config.Collectors = GetDefaults()
	return config
}

// parseTestFlags replaces testConfig with one parsed from args, like the tests
// used to do with kingpin.CommandLine.Parse.
func parseTestFlags(args []string) (*NodeCollectorConfig, error) {
	// Collector enable flags (--[no-]collector.<name>) are registered on
	// kingpin.CommandLine, so handle them here.
	collectors := GetDefaults()
	var rest []string
	for _, arg := range args {
		name, enabled := strings.TrimPrefix(arg, "--collector."), true
		if strings.HasPrefix(arg, "--no-collector.") {
			name, enabled = strings.TrimPrefix(arg, "--no-collector."), false
		}
		if _, ok := factories[name]; ok && name != arg {
			collectors[name] = enabled
			continue
		}
		rest = append(rest, arg)
	}
	a := kingpin.New("test", "")
	config := AddFlags(a)
	if _, err := a.Parse(rest); err != nil {
		return nil, err
	}
	config.Collectors = collectors
	testConfig = config
	return config, nil
}
