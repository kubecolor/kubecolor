package kubectl

import (
	"slices"
	"strings"
	"testing"

	"github.com/kubecolor/kubecolor/testutil"
)

// func TestInspectSubcommandInfo(args []string) (*SubcommandInfo, bool) {
func TestInspectSubcommandInfo(t *testing.T) {
	tests := []struct {
		args     string
		expected *SubcommandInfo
	}{
		{"get pods", &SubcommandInfo{Subcommand: Get}},
		{"get pod", &SubcommandInfo{Subcommand: Get}},
		{"get po", &SubcommandInfo{Subcommand: Get}},

		{"get pod -o wide", &SubcommandInfo{Subcommand: Get, Output: OutputWide}},
		{"get pod -o=wide", &SubcommandInfo{Subcommand: Get, Output: OutputWide}},
		{"get pod -owide", &SubcommandInfo{Subcommand: Get, Output: OutputWide}},

		{"get pod -o json", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},
		{"get pod -o=json", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},
		{"get pod -ojson", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},

		{"get pod -o yaml", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},
		{"get pod -o=yaml", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},
		{"get pod -oyaml", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},

		{"get pod --output json", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},
		{"get pod --output=json", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},
		{"get pod --output yaml", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},
		{"get pod --output=yaml", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},
		{"get pod -o JSON", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},
		{"get pod --output=Json", &SubcommandInfo{Subcommand: Get, Output: OutputJSON}},
		{"get pod -oYAML", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},
		{"get pod --output Yaml", &SubcommandInfo{Subcommand: Get, Output: OutputYAML}},
		{"get pod -o WIDE", &SubcommandInfo{Subcommand: Get, Output: OutputOther}},
		{"get pod --output wide", &SubcommandInfo{Subcommand: Get, Output: OutputWide}},
		{"get pod --output=wide", &SubcommandInfo{Subcommand: Get, Output: OutputWide}},

		{"get pod --no-headers", &SubcommandInfo{Subcommand: Get, NoHeader: true}},
		{"get pod -w", &SubcommandInfo{Subcommand: Get, Watch: true}},
		{"get pod --watch", &SubcommandInfo{Subcommand: Get, Watch: true}},
		{"get pod --no-headers=false", &SubcommandInfo{Subcommand: Get}},
		{"get pod --watch=false", &SubcommandInfo{Subcommand: Get}},
		{"get pod -w=false", &SubcommandInfo{Subcommand: Get}},
		{"get pod --watch-only=false", &SubcommandInfo{Subcommand: Get}},
		{"logs pod-aaa --follow=false", &SubcommandInfo{Subcommand: Logs}},
		{"logs pod-aaa -f=false", &SubcommandInfo{Subcommand: Logs}},
		{"delete pod pod-aaa --interactive=false", &SubcommandInfo{Subcommand: Delete}},
		{"get pod -h", &SubcommandInfo{Subcommand: Get, Help: true}},
		{"get pod --help", &SubcommandInfo{Subcommand: Get, Help: true}},

		{"get pod --output custom-columns=NAME:.metadata.name", &SubcommandInfo{Subcommand: Get, Output: OutputCustomColumns}},
		{"get pod --output=custom-columns=NAME:.metadata.name", &SubcommandInfo{Subcommand: Get, Output: OutputCustomColumns}},
		{"get pod --output custom-columns-file=./foo.txt", &SubcommandInfo{Subcommand: Get, Output: OutputCustomColumnsFile}},
		{"get pod --output=custom-columns-file=./foo.txt", &SubcommandInfo{Subcommand: Get, Output: OutputCustomColumnsFile}},

		{"get pod --output name", &SubcommandInfo{Subcommand: Get, Output: OutputOther}},
		{"get pod --output=name", &SubcommandInfo{Subcommand: Get, Output: OutputOther}},
		{"get pod --output jsonpath=...", &SubcommandInfo{Subcommand: Get, Output: OutputOther}},
		{"get pod --output=jsonpath=...", &SubcommandInfo{Subcommand: Get, Output: OutputOther}},

		{"describe pod pod-aaa", &SubcommandInfo{Subcommand: Describe}},
		{"top pod", &SubcommandInfo{Subcommand: Top}},
		{"top pods", &SubcommandInfo{Subcommand: Top}},

		{"api-versions", &SubcommandInfo{Subcommand: APIVersions}},

		{"explain pod", &SubcommandInfo{Subcommand: Explain}},
		{"explain pod --recursive=true", &SubcommandInfo{Subcommand: Explain, Recursive: true}},
		{"explain pod --recursive", &SubcommandInfo{Subcommand: Explain, Recursive: true}},

		{"version", &SubcommandInfo{Subcommand: Version}},
		{"version --client", &SubcommandInfo{Subcommand: Version, Client: true}},
		{"version -o json", &SubcommandInfo{Subcommand: Version, Output: OutputJSON}},
		{"version -o yaml", &SubcommandInfo{Subcommand: Version, Output: OutputYAML}},

		{"apply", &SubcommandInfo{Subcommand: Apply}},
		{"apply edit-last-applied deployments.apps/whoami", &SubcommandInfo{Subcommand: Apply, EditLastApplied: true}},
		{"apply -f edit-last-applied", &SubcommandInfo{Subcommand: Apply, EditLastApplied: false, Follow: true}},
		{"apply deployments.apps/whoami edit-last-applied", &SubcommandInfo{Subcommand: Apply, EditLastApplied: false}},
		{"get edit-last-applied", &SubcommandInfo{Subcommand: Get, EditLastApplied: false}},
		{"apply set-last-applied -f deploy.yaml", &SubcommandInfo{Subcommand: Apply, SetLastApplied: true, Follow: true}},
		{"apply view-last-applied deployments.apps/whoami", &SubcommandInfo{Subcommand: Apply, ViewLastApplied: true}},
		{"apply view-last-applied deployments.apps/whoami -o json", &SubcommandInfo{Subcommand: Apply, ViewLastApplied: true, Output: OutputJSON}},

		{"auth can-i get pods", &SubcommandInfo{Subcommand: Auth, AuthCanI: true}},
		{"auth can-i --list", &SubcommandInfo{Subcommand: Auth, AuthCanI: true, List: true}},
		{"auth can-i --list --no-headers", &SubcommandInfo{Subcommand: Auth, AuthCanI: true, List: true, NoHeader: true}},
		{"auth whoami", &SubcommandInfo{Subcommand: Auth, AuthWhoami: true}},
		{"auth whoami -o json", &SubcommandInfo{Subcommand: Auth, AuthWhoami: true, Output: OutputJSON}},
		{"auth whoami -o yaml", &SubcommandInfo{Subcommand: Auth, AuthWhoami: true, Output: OutputYAML}},
		{"auth reconcile -f role.yaml", &SubcommandInfo{Subcommand: Auth, AuthReconcile: true, Follow: true}},
		{"auth reconcile -f role.yaml --dry-run=client", &SubcommandInfo{Subcommand: Auth, AuthReconcile: true, Follow: true}},
		{"auth", &SubcommandInfo{Subcommand: Auth}},

		{"rollout history deployment/nginx", &SubcommandInfo{Subcommand: Rollout, RolloutHistory: true}},
		{"rollout history deployment/nginx --revision=2", &SubcommandInfo{Subcommand: Rollout, RolloutHistory: true}},
		{"rollout restart deployment/history", &SubcommandInfo{Subcommand: Rollout}},

		{"rsh", &SubcommandInfo{Subcommand: Rsh}},

		{"testplugin", &SubcommandInfo{Subcommand: KubectlPlugin}},
		{"testplugin with args", &SubcommandInfo{Subcommand: KubectlPlugin}},
		{"my-plugin with multiple words", &SubcommandInfo{Subcommand: KubectlPlugin}},
		// Args are not allowed in-between
		{"my-plugin --hello with multiple words", &SubcommandInfo{Subcommand: Unknown}},
		// No plugin found, but it's not help either (e.g "oc login")
		{"my-non-existing-plugin", &SubcommandInfo{Subcommand: Unknown}},
		{"my-non-existing-plugin --help", &SubcommandInfo{Subcommand: Unknown, Help: true}},

		{"get pods -- --help", &SubcommandInfo{Subcommand: Get}},
		{"-- --help", &SubcommandInfo{Subcommand: Unknown, Help: true}},

		{"", &SubcommandInfo{Subcommand: Unknown, Help: true}},
		{"--only-some-flag", &SubcommandInfo{Subcommand: Unknown, Help: true}},

		{"delete --interactive", &SubcommandInfo{Subcommand: Delete, Interactive: true}},
		{"delete -i", &SubcommandInfo{Subcommand: Delete, Interactive: true}},

		// global flags with values before the subcommand must not have their
		// value mistaken for the subcommand
		{"-n config get pod", &SubcommandInfo{Subcommand: Get}},
		{"--namespace config get pod", &SubcommandInfo{Subcommand: Get}},
		{"--namespace=config get pod", &SubcommandInfo{Subcommand: Get}},
		{"-nconfig get pod", &SubcommandInfo{Subcommand: Get}},
		{"--context logs get pod", &SubcommandInfo{Subcommand: Get}},
		{"--kubeconfig apply describe pod", &SubcommandInfo{Subcommand: Describe}},
		{"-s top --user exec get pod -o wide", &SubcommandInfo{Subcommand: Get, Output: OutputWide}},
		{"-v 6 --insecure-skip-tls-verify get pod", &SubcommandInfo{Subcommand: Get}},
		{"-n get", &SubcommandInfo{Subcommand: Unknown, Help: true}},
		{"--context testplugin get pod", &SubcommandInfo{Subcommand: Get}},
	}

	pluginHandler := TestPluginHandler{LookupMap: map[string]string{
		"testplugin":                    "/bin/testplugin",
		"my_plugin-with-multiple-words": "/bin/my_plugin-with-multiple-words",
	}}

	for _, tc := range tests {
		t.Run(tc.args, func(t *testing.T) {
			t.Parallel()
			s := InspectSubcommandInfo(strings.Fields(tc.args), pluginHandler)
			testutil.Equal(t, s, tc.expected)
		})
	}
}

func TestInspectSubcommandInfoBundledWatch(t *testing.T) {
	tests := []struct {
		args   string
		watch  bool
		output Output
	}{
		{args: "get pods -Aw", watch: true},
		{args: "get pods -wA", watch: true},
		{args: "get pods -A -w", watch: true},
		{args: "get pods -Awojson", watch: true, output: OutputJSON},
		{args: "get pods -Aowide", output: OutputWide},
		{args: "get pods -Awo json", watch: true, output: OutputJSON},
		{args: "get pods -Ao=wide", output: OutputWide},
		{args: "get pods -nwork"},
		{args: "get pods -Anwork"},
		{args: "get pods -n work"},
		{args: "get pods -lapp=web"},
		{args: "get pods -Alapp=web"},
		{args: "get pods -l app=web"},
		{args: "get pods -fwatch.yaml"},
		{args: "get pods -Afwatch.yaml"},
		{args: "get pods -- -Aw"},
		{args: "get pods -Aw -- -ojson", watch: true},
	}
	for _, tc := range tests {
		t.Run(tc.args, func(t *testing.T) {
			info := InspectSubcommandInfo(strings.Fields(tc.args), TestPluginHandler{})
			testutil.Equal(t, Get, info.Subcommand)
			testutil.Equal(t, tc.watch, info.Watch)
			testutil.Equal(t, tc.output, info.Output)
			testutil.Equal(t, !tc.watch, info.SupportsPager())
		})
	}
}

func TestExpandShortBooleanFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "nil", args: nil, want: nil},
		{
			name: "nothing expanded",
			args: []string{"get", "-w"},
			want: []string{"get", "-w"},
		},
		{
			name: "expand flags",
			args: []string{"get", "-Aw"},
			want: []string{"get", "-A", "-w"},
		},
		{
			name: "expand with equal",
			args: []string{"get", "-Aw=true"},
			want: []string{"get", "-A", "-w=true"},
		},
		{
			name: "non-boolean flag",
			args: []string{"get", "-owide"},
			want: []string{"get", "-owide"},
		},
		{
			name: "expand but dont expand non-boolean flag",
			args: []string{"get", "-Aowide"},
			want: []string{"get", "-A", "-owide"},
		},
		{
			name: "non-boolean with equal",
			args: []string{"get", "-Ao=wide"},
			want: []string{"get", "-A", "-o=wide"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := slices.Collect(expandShortBooleanFlags(test.args))
			testutil.Equal(t, test.want, got)
		})
	}
}

func TestParseArgFlag(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantFlag  string
		wantValue string
	}{
		{
			name:      "empty",
			args:      nil,
			wantFlag:  "",
			wantValue: "",
		},

		{
			name:      "single long",
			args:      []string{"--output"},
			wantFlag:  "--output",
			wantValue: "",
		},
		{
			name:      "long 2 args",
			args:      []string{"--output", "wide"},
			wantFlag:  "--output",
			wantValue: "wide",
		},
		{
			name:      "long equals",
			args:      []string{"--output=wide"},
			wantFlag:  "--output",
			wantValue: "wide",
		},
		{
			name:      "long double equals",
			args:      []string{"--output=wide"},
			wantFlag:  "--output",
			wantValue: "wide",
		},

		{
			name:      "single short",
			args:      []string{"-o"},
			wantFlag:  "-o",
			wantValue: "",
		},
		{
			name:      "short 2 args",
			args:      []string{"-o", "wide"},
			wantFlag:  "-o",
			wantValue: "wide",
		},
		{
			name:      "short smushed",
			args:      []string{"-owide"},
			wantFlag:  "-o",
			wantValue: "wide",
		},
		{
			name:      "short equals",
			args:      []string{"-o=wide"},
			wantFlag:  "-o",
			wantValue: "wide",
		},
		{
			name:      "short double equals",
			args:      []string{"-o==wide"},
			wantFlag:  "-o",
			wantValue: "=wide",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flag, value := parseArgFlag(tc.args)
			testutil.Equalf(t, tc.wantFlag, flag, "flag of %v", tc.args)
			testutil.Equalf(t, tc.wantValue, value, "value of %v", tc.args)
		})
	}
}

type TestPluginHandler struct {
	LookupMap map[string]string
}

// Ensure it implements the interface
var _ PluginHandler = TestPluginHandler{}

// Lookup implements PluginHandler
func (t TestPluginHandler) Lookup(filename string) (string, bool) {
	path, found := t.LookupMap[filename]
	return path, found
}

func TestSupportsColoringCompletion(t *testing.T) {
	tests := []struct {
		args     string
		expected bool
	}{
		{args: "completion zsh", expected: false},
		{args: "completion bash", expected: false},
		{args: "completion --help", expected: true},
		{args: "get pods", expected: true},
	}
	for _, tc := range tests {
		t.Run(tc.args, func(t *testing.T) {
			info := InspectSubcommandInfo(strings.Fields(tc.args), TestPluginHandler{})
			testutil.Equal(t, tc.expected, info.SupportsColoring())
		})
	}
}
