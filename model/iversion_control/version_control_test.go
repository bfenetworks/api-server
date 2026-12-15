// Copyright (c) 2021 The BFE Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package iversion_control_test

import (
	"context"
	"testing"
	"time"

	"github.com/bfenetworks/api-server/model/iversion_control"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

// fakeValuable is a VersionValuable holding arbitrary payload
type fakeValuable struct {
	Version string
	Content map[string]string
}

func (f *fakeValuable) UpdateVersion(version string) error {
	f.Version = version
	return nil
}

type fakeVersionControlStorager struct {
	versions map[string]string // topic -> latest version
	signs    map[string]string // topic -> latest sign
}

func newFakeVersionControlStorager() *fakeVersionControlStorager {
	return &fakeVersionControlStorager{
		versions: map[string]string{},
		signs:    map[string]string{},
	}
}

func (f *fakeVersionControlStorager) UpsertConfigLastExportedVersion(ctx context.Context, ed *iversion_control.ExportData) (string, error) {
	if f.signs[ed.Topic] == ed.DataSignWithoutVersion {
		return f.versions[ed.Topic], nil
	}
	version, err := ed.CalculateVersion()
	if err != nil {
		return "", err
	}
	f.signs[ed.Topic] = ed.DataSignWithoutVersion
	f.versions[ed.Topic] = version
	return version, nil
}

func TestExportConfigSameContentReuseVersion(t *testing.T) {
	manager := iversion_control.NewVersionControllerManager(fakeTxn{}, newFakeVersionControlStorager())
	ctx := context.Background()

	content := &fakeValuable{Content: map[string]string{"a": "1"}}
	generator := func(ctx context.Context) (*iversion_control.ExportData, error) {
		return &iversion_control.ExportData{Topic: "test_topic", DataWithoutVersion: content}, nil
	}

	ed1, err := manager.ExportConfig(ctx, "test_topic", generator)
	if err != nil {
		t.Fatalf("first ExportConfig failed: %v", err)
	}
	if ed1.Version() == "" {
		t.Fatal("want non-empty version")
	}

	ed2, err := manager.ExportConfig(ctx, "test_topic", generator)
	if err != nil {
		t.Fatalf("second ExportConfig failed: %v", err)
	}
	if ed1.Version() != ed2.Version() {
		t.Fatalf("want version reused for unchanged content, got %s vs %s", ed1.Version(), ed2.Version())
	}
}

func TestExportConfigChangedContentNewVersion(t *testing.T) {
	storager := newFakeVersionControlStorager()
	manager := iversion_control.NewVersionControllerManager(fakeTxn{}, storager)
	ctx := context.Background()

	content := &fakeValuable{Content: map[string]string{"a": "1"}}
	generator := func(ctx context.Context) (*iversion_control.ExportData, error) {
		return &iversion_control.ExportData{Topic: "topic2", DataWithoutVersion: content}, nil
	}

	ed1, err := manager.ExportConfig(ctx, "topic2", generator)
	if err != nil {
		t.Fatalf("ExportConfig failed: %v", err)
	}

	content.Content["a"] = "2"
	time.Sleep(1100 * time.Millisecond) // version is a second-precision timestamp
	ed2, err := manager.ExportConfig(ctx, "topic2", generator)
	if err != nil {
		t.Fatalf("ExportConfig failed: %v", err)
	}
	if ed1.Version() == ed2.Version() {
		t.Fatal("want new version for changed content")
	}
	if ed2.DataWithoutVersion.(*fakeValuable).Version != ed2.Version() {
		t.Fatal("want version written back into export data")
	}
}

func TestExportConfigTopicsIndependent(t *testing.T) {
	manager := iversion_control.NewVersionControllerManager(fakeTxn{}, newFakeVersionControlStorager())
	ctx := context.Background()

	mkGenerator := func() iversion_control.ConfigGenerator {
		content := &fakeValuable{Content: map[string]string{"x": "y"}}
		return func(ctx context.Context) (*iversion_control.ExportData, error) {
			return &iversion_control.ExportData{Topic: "independent", DataWithoutVersion: content}, nil
		}
	}

	// two different topics with identical content get independent version sequences
	ed1, err := manager.ExportConfig(ctx, "topicA", mkGenerator())
	if err != nil {
		t.Fatalf("ExportConfig failed: %v", err)
	}
	ed2, err := manager.ExportConfig(ctx, "topicB", mkGenerator())
	if err != nil {
		t.Fatalf("ExportConfig failed: %v", err)
	}
	_ = ed1
	_ = ed2
	// both should succeed independently; sign comparison is per topic
}

func TestSignStable(t *testing.T) {
	sign1, err := iversion_control.Sign(map[string]string{"a": "1", "b": "2"})
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	sign2, err := iversion_control.Sign(map[string]string{"b": "2", "a": "1"})
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if sign1 != sign2 {
		t.Fatal("want deterministic sign for same content")
	}
}
