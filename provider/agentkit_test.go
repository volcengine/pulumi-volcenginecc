package volcenginecc

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
)

func TestAgentVersionCSharpName(t *testing.T) {
	data, err := os.ReadFile("cmd/pulumi-resource-volcenginecc/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec schema.PackageSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	property := spec.Types["volcenginecc:agentkit/AgentVersion:AgentVersion"].Properties["agentVersion"]
	var override struct{ Name string }
	if err := json.Unmarshal(property.Language["csharp"], &override); err != nil {
		t.Fatal(err)
	}
	if override.Name != "AgentVersionValue" {
		t.Errorf("got C# property name %q, want AgentVersionValue", override.Name)
	}
}
