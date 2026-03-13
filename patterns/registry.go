package patterns

import "github.com/0xD8C4A475/ugh/matcher"

// All returns all registered error patterns from all tools.
func All() []*matcher.ErrorPattern {
	var all []*matcher.ErrorPattern
	all = append(all, GCCPatterns()...)
	all = append(all, ClangPatterns()...)
	all = append(all, PythonPatterns()...)
	all = append(all, PipPatterns()...)
	all = append(all, NodePatterns()...)
	all = append(all, RustcPatterns()...)
	all = append(all, CargoPatterns()...)
	all = append(all, GoPatterns()...)
	all = append(all, DockerPatterns()...)
	all = append(all, GitPatterns()...)
	all = append(all, KubernetesPatterns()...)
	all = append(all, JavaPatterns()...)
	all = append(all, TypeScriptPatterns()...)
	all = append(all, CMakePatterns()...)
	all = append(all, MakePatterns()...)
	all = append(all, LinuxPatterns()...)
	all = append(all, NetworkPatterns()...)
	return all
}
