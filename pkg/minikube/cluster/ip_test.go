/*
Copyright 2026 The Kubernetes Authors All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cluster

import (
	"testing"

	"k8s.io/minikube/pkg/libmachine/host"
	"k8s.io/minikube/pkg/minikube/driver"
	"k8s.io/minikube/pkg/minikube/tests"
)

// TestHostIPSSH checks that the ssh driver returns the local address used to reach the ssh host
func TestHostIPSSH(t *testing.T) {
	h := &host.Host{
		DriverName: driver.SSH,
		Driver:     &tests.MockDriver{IP: "127.0.0.1", T: t},
	}
	ip, err := HostIP(h, "test")
	if err != nil {
		t.Fatalf("HostIP() error: %v", err)
	}
	if ip.String() != "127.0.0.1" {
		t.Errorf("HostIP() = %s, want 127.0.0.1", ip)
	}
}
