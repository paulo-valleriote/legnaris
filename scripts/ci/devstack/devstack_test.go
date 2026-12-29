package devstack_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func workingCopy(t *testing.T, name string, linked bool) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "scripts"), 0o755))
	for _, script := range []string{"dev.sh", "dev-env.sh", "dev-paid.sh"} {
		data, err := os.ReadFile(filepath.Join("..", "..", script))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(root, "scripts", script), data, 0o755))
	}
	if linked {
		require.NoError(t, os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: elsewhere\n"), 0o644))
		return root
	}
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o755))
	return root
}

func bash(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "bash", args...)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + t.TempDir()}, env...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func devEnv(t *testing.T, root string, env ...string) (map[string]string, error) {
	t.Helper()
	output, err := bash(t, env, "-c", `. "$1/scripts/dev-env.sh"; dev_env "$1" || exit 1
for key in MONGO_CONTAINER RABBIT_CONTAINER MONGO_KEYFILE_VOLUME API_PORT WEB_PORT MONGO_PORT RABBIT_PORT; do printf '%s=%s\n' "$key" "${!key:-}"; done
for key in EMAIL_RELAY_METRICS_ADDR EMAIL_WORKER_METRICS_ADDR; do printf '%s=%s\n' "$key" "$(printenv "$key")"; done`, "_", root)
	values := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		key, value, _ := strings.Cut(line, "=")
		values[key] = value
	}
	return values, err
}

func TestDevEnv(t *testing.T) {
	usual := map[string]string{
		"MONGO_CONTAINER": "legnaris-mongo", "RABBIT_CONTAINER": "legnaris-rabbitmq",
		"MONGO_KEYFILE_VOLUME": "legnaris-dev-mongo-keyfile",
		"API_PORT":             "8080", "WEB_PORT": "5173", "MONGO_PORT": "27017", "RABBIT_PORT": "5672",
		"EMAIL_RELAY_METRICS_ADDR": "", "EMAIL_WORKER_METRICS_ADDR": "",
	}
	tests := []struct {
		name    string
		linked  bool
		env     []string
		want    map[string]string
		wantErr bool
	}{
		{name: "Edge: a worktree forced to the usual names", linked: true, env: []string{"DEV_INSTANCE=main"}, want: usual},
		{name: "Edge: explicit ports win", env: []string{"DEV_INSTANCE=b", "PORT=9000", "WEB_PORT=3000", "MONGO_PORT=28000", "RABBITMQ_PORT=6000", "EMAIL_RELAY_METRICS_ADDR=:1", "EMAIL_WORKER_METRICS_ADDR=:2"}, want: map[string]string{"API_PORT": "9000", "WEB_PORT": "3000", "MONGO_PORT": "28000", "RABBIT_PORT": "6000", "EMAIL_RELAY_METRICS_ADDR": ":1", "EMAIL_WORKER_METRICS_ADDR": ":2", "MONGO_CONTAINER": "legnaris-mongo-b"}},
		{name: "Error: an instance name with a space", env: []string{"DEV_INSTANCE=a b"}, wantErr: true},
		{name: "Error: an instance name that is too long", env: []string{"DEV_INSTANCE=" + strings.Repeat("a", 41)}, wantErr: true},
		{name: "Happy path: the main checkout keeps the usual names and ports", want: usual},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := devEnv(t, workingCopy(t, "legnaris", tc.linked), tc.env...)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			for key, value := range tc.want {
				assert.Equal(t, value, got[key], key)
			}
		})
	}
}

func TestDevEnvOfWorktrees(t *testing.T) {
	root := workingCopy(t, "My Feature_X", true)
	first, err := devEnv(t, root)
	require.NoError(t, err)
	again, err := devEnv(t, root)
	require.NoError(t, err)
	other, err := devEnv(t, workingCopy(t, "My Feature_X", true))
	require.NoError(t, err)

	t.Run("Edge: the same copy always gets the same values", func(t *testing.T) {
		assert.Equal(t, first, again)
	})
	t.Run("Edge: copies with the same folder name get different names", func(t *testing.T) {
		assert.NotEqual(t, first["MONGO_CONTAINER"], other["MONGO_CONTAINER"])
		assert.NotEqual(t, first["MONGO_KEYFILE_VOLUME"], other["MONGO_KEYFILE_VOLUME"])
	})
	t.Run("Happy path: the name is valid for Docker and the ports move", func(t *testing.T) {
		assert.Regexp(t, `^legnaris-mongo-my-feature-x-[0-9]+$`, first["MONGO_CONTAINER"])
		assert.NotEqual(t, "8080", first["API_PORT"])
		assert.NotEqual(t, "5173", first["WEB_PORT"])
		assert.Regexp(t, `^:19[0-9]{3}$`, first["EMAIL_WORKER_METRICS_ADDR"])
	})
}

func stubs(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	docker := "#!/bin/sh\necho \"$*\" >>\"" + calls + "\"\n[ \"$1\" = port ] && echo '27999/tcp -> 0.0.0.0:27999'\nexit 0\n"
	for name, body := range map[string]string{"docker": docker, "go": "#!/bin/sh\nexit 1\n", "node": "#!/bin/sh\n", "npm": "#!/bin/sh\n"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755))
	}
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), calls
}

func TestStoppingACopyRemovesOnlyItsOwnResources(t *testing.T) {
	path, calls := stubs(t)
	output, err := bash(t, []string{path, "DEV_INSTANCE=b"}, filepath.Join(workingCopy(t, "legnaris", false), "scripts", "dev.sh"))
	require.Error(t, err, output)
	data, err := os.ReadFile(calls)
	require.NoError(t, err, output)

	log := string(data)
	require.Contains(t, log, "run -d --rm --name legnaris-mongo-b ", output)
	assert.Contains(t, log, "rm -fv legnaris-mongo-b legnaris-rabbitmq-b\n")
	assert.Equal(t, 2, strings.Count(log, "volume rm -f legnaris-dev-mongo-keyfile-b\n"), "once before the start and once on exit")
	for _, line := range strings.Split(log, "\n") {
		for _, field := range strings.Fields(line) {
			assert.NotContains(t, []string{"legnaris-mongo", "legnaris-rabbitmq", "legnaris-dev-mongo-keyfile"}, field, line)
		}
	}
}

func TestMongoListensOnTheChosenPort(t *testing.T) {
	path, calls := stubs(t)
	output, err := bash(t, []string{path, "MONGO_PORT=28000"}, filepath.Join(workingCopy(t, "legnaris", false), "scripts", "dev.sh"))
	require.Error(t, err, output)
	data, err := os.ReadFile(calls)
	require.NoError(t, err, output)

	for _, want := range []string{
		"-p 28000:28000",
		"--keyFile /etc/mongo-keyfile/keyfile --port 28000\n",
		"legnaris-mongo mongosh --quiet --port 28000 --eval",
		"-e MONGO_RS_MEMBER=localhost:28000 -e MONGO_PORT=28000",
	} {
		assert.Contains(t, string(data), want, output)
	}
}

func TestDevPaidLetsDockerReportAStoppedStack(t *testing.T) {
	dir := t.TempDir()
	docker := "#!/bin/sh\necho \"No such container: $2\" >&2\nexit 1\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "docker"), []byte(docker), 0o755))
	path := "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")

	output, err := bash(t, []string{path}, filepath.Join(workingCopy(t, "legnaris", false), "scripts", "dev-paid.sh"), "you@example.com")

	require.Error(t, err)
	assert.Contains(t, output, "No such container")
}

func TestASymlinkedWorktreeKeepsItsIdentity(t *testing.T) {
	root := workingCopy(t, "feature", true)
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(root, link))
	path, calls := stubs(t)

	for _, dir := range []string{root, link} {
		output, err := bash(t, []string{path}, filepath.Join(dir, "scripts", "dev-paid.sh"), "you@example.com")
		require.NoError(t, err, output)
	}
	data, err := os.ReadFile(calls)
	require.NoError(t, err)

	var containers []string
	for _, line := range strings.Split(string(data), "\n") {
		if name, ok := strings.CutPrefix(line, "port "); ok {
			containers = append(containers, name)
		}
	}
	require.Len(t, containers, 2)
	assert.Equal(t, containers[0], containers[1], "Edge: the real path names the copy")
}

func TestDevRefusesAStackStartedElsewhere(t *testing.T) {
	root := workingCopy(t, "legnaris", false)
	real, err := filepath.EvalSymlinks(root)
	require.NoError(t, err)

	tests := []struct {
		name    string
		owner   string
		refused bool
	}{
		{name: "Edge: an unlabelled container is replaced", owner: ""},
		{name: "Edge: a container this folder started is replaced", owner: real},
		{name: "Error: a container of another folder is left alone", owner: "/elsewhere/my clone", refused: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path, calls := stubs(t)
			dir, _, _ := strings.Cut(strings.TrimPrefix(path, "PATH="), string(os.PathListSeparator))
			docker := "#!/bin/sh\necho \"$*\" >>\"" + calls + "\"\n[ \"$1\" = inspect ] && echo '" + tc.owner + "'\nexit 0\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "docker"), []byte(docker), 0o755))

			output, err := bash(t, []string{path}, filepath.Join(root, "scripts", "dev.sh"))
			require.Error(t, err, output)
			data, err := os.ReadFile(calls)
			require.NoError(t, err, output)

			if tc.refused {
				assert.Contains(t, output, "belongs to the stack of /elsewhere/my clone")
				assert.NotContains(t, string(data), "rm ")
				assert.NotContains(t, string(data), "run ")
				return
			}
			assert.Contains(t, string(data), "--label legnaris.dev.dir="+real+" ", output)
		})
	}
}

func TestLoadTestsTargetTheCopyTheyRunIn(t *testing.T) {
	tests := []struct {
		name   string
		env    []string
		target string
		want   string
	}{
		{name: "Edge: an explicit BASE_URL wins", env: []string{"DEV_INSTANCE=b", "BASE_URL=http://api.test"}, target: "loadtest", want: "BASE_URL=http://api.test "},
		{name: "Happy path: the main checkout", target: "loadtest-seed", want: "BASE_URL=http://localhost:8080 "},
		{name: "Happy path: a named copy", env: []string{"DEV_INSTANCE=b", "PORT=9000"}, target: "loadtest", want: "BASE_URL=http://localhost:9000 "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := workingCopy(t, "legnaris", false)
			makefile, err := os.ReadFile(filepath.Join("..", "..", "..", "Makefile"))
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(root, "Makefile"), makefile, 0o644))
			path, calls := stubs(t)

			cmd := exec.CommandContext(context.Background(), "make", "-C", root, tc.target)
			cmd.Env = append([]string{path, "TMPDIR=" + t.TempDir()}, tc.env...)
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, string(output))
			data, err := os.ReadFile(calls)
			require.NoError(t, err)

			assert.Contains(t, string(data), tc.want)
		})
	}
}

func loadTest(t *testing.T, root, target string, env ...string) (string, string, error) {
	t.Helper()
	makefile, err := os.ReadFile(filepath.Join("..", "..", "..", "Makefile"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "Makefile"), makefile, 0o644))
	path, calls := stubs(t)

	cmd := exec.CommandContext(context.Background(), "make", "-C", root, target)
	cmd.Env = append([]string{path, "TMPDIR=" + t.TempDir()}, env...)
	output, runErr := cmd.CombinedOutput()
	data, err := os.ReadFile(calls)
	if !os.IsNotExist(err) {
		require.NoError(t, err)
	}
	return string(data), string(output), runErr
}

func TestLoadTestsFollowTheDerivedPort(t *testing.T) {
	for _, target := range []string{"loadtest", "loadtest-seed"} {
		t.Run("Happy path: "+target+" in a worktree", func(t *testing.T) {
			root := workingCopy(t, "feature", true)
			real, err := filepath.EvalSymlinks(root)
			require.NoError(t, err)
			values, err := devEnv(t, real)
			require.NoError(t, err)
			require.NotEqual(t, "8080", values["API_PORT"])

			calls, output, err := loadTest(t, root, target)

			require.NoError(t, err, output)
			assert.Contains(t, calls, "BASE_URL=http://localhost:"+values["API_PORT"]+" ")
		})
		t.Run("Error: "+target+" with a bad DEV_INSTANCE", func(t *testing.T) {
			calls, output, err := loadTest(t, workingCopy(t, "legnaris", false), target, "DEV_INSTANCE=Feature_B")

			require.Error(t, err)
			assert.Contains(t, output, "DEV_INSTANCE must be")
			assert.Empty(t, calls)
		})
	}
}

func TestDevPaidUsesTheContainerAndPortOfItsCopy(t *testing.T) {
	path, calls := stubs(t)
	output, err := bash(t, []string{path, "DEV_INSTANCE=b"}, filepath.Join(workingCopy(t, "legnaris", false), "scripts", "dev-paid.sh"), "you@example.com")
	require.NoError(t, err, output)
	data, err := os.ReadFile(calls)
	require.NoError(t, err)

	assert.Contains(t, string(data), "legnaris-mongo-b mongosh")
	assert.Contains(t, string(data), "@localhost:27999/")
}
