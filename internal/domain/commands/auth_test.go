package commands_test

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/dig"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	"github.com/rios0rios0/autobump/internal/infrastructure/repositories"
	"github.com/rios0rios0/autobump/test/domain/entitybuilders"
	gitInfra "github.com/rios0rios0/gitforge/v4/pkg/git/infrastructure"
	gitforgeEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
)

func TestCollectSSHAuthMethodsExtended(t *testing.T) {
	t.Parallel()

	t.Run("should not panic when no SSH config is set", func(t *testing.T) {
		t.Parallel()

		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig()

		// when / then
		assert.NotPanics(t, func() {
			_ = commands.CollectSSHAuthMethods(globalConfig)
		})
	})

	t.Run("should not panic when SSH key path does not exist", func(t *testing.T) {
		t.Parallel()

		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithSSHKeyPath("/nonexistent/key").
			BuildGlobalConfig()

		// when / then
		assert.NotPanics(t, func() {
			_ = commands.CollectSSHAuthMethods(globalConfig)
		})
	})

	t.Run("should return methods when SSH key exists", func(t *testing.T) {
		t.Parallel()

		// given
		keyData := generateTestSSHKey(t)
		tmpDir := t.TempDir()
		keyPath := tmpDir + "/test_key"
		require.NoError(t, os.WriteFile(keyPath, keyData, 0o600))

		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithSSHKeyPath(keyPath).
			BuildGlobalConfig()

		// when
		methods := commands.CollectSSHAuthMethods(globalConfig)

		// then
		assert.NotEmpty(t, methods)
	})
}

// TestCollectAuthMethods is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCollectAuthMethods(t *testing.T) {
	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return nil when service type is unknown", func(t *testing.T) {
		// given
		registry := repositories.NewProviderRegistry()
		commands.SetProviderRegistry(registry)
		globalConfig := entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig()
		projectConfig := entitybuilders.NewProjectConfigBuilder().BuildProjectConfig()

		// when
		methods := commands.CollectAuthMethods(gitforgeEntities.UNKNOWN, "user", globalConfig, projectConfig)

		// then
		assert.Nil(t, methods)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return nil when providerRegistry is nil", func(t *testing.T) {
		// given
		commands.SetProviderRegistry(nil)
		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithGitHubAccessToken("token").
			BuildGlobalConfig()
		projectConfig := entitybuilders.NewProjectConfigBuilder().BuildProjectConfig()

		// when
		methods := commands.CollectAuthMethods(gitforgeEntities.GITHUB, "user", globalConfig, projectConfig)

		// then
		assert.Nil(t, methods)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return auth methods for valid GitHub config", func(t *testing.T) {
		// given
		container := dig.New()
		require.NoError(t, repositories.RegisterProviders(container))
		var registry *repositories.ProviderRegistry
		require.NoError(t, container.Invoke(func(r *repositories.ProviderRegistry) {
			registry = r
		}))
		commands.SetProviderRegistry(registry)

		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithGitHubAccessToken("ghp_test_token").
			BuildGlobalConfig()
		projectConfig := entitybuilders.NewProjectConfigBuilder().BuildProjectConfig()

		// when
		methods := commands.CollectAuthMethods(gitforgeEntities.GITHUB, "user", globalConfig, projectConfig)

		// then
		assert.NotEmpty(t, methods)
	})
}

// TestCollectSSHAuthMethodsWithSocket is deliberately not parallel: it calls t.Setenv, which the runtime forbids in a parallel test.
func TestCollectSSHAuthMethodsWithSocket(t *testing.T) {
	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return methods from explicit SSH auth sock", func(t *testing.T) {
		// given
		socketPath := filepath.Join(t.TempDir(), "test-agent.sock")
		listener, err := net.Listen("unix", socketPath)
		require.NoError(t, err)
		defer listener.Close()

		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithSSHAuthSock(socketPath).
			BuildGlobalConfig()

		// when
		methods := commands.CollectSSHAuthMethods(globalConfig)

		// then
		assert.NotEmpty(t, methods)
	})

	t.Run("should auto-detect SSH_AUTH_SOCK when no explicit config", func(t *testing.T) {
		// given
		socketPath := filepath.Join(t.TempDir(), "test.sock")
		listener, err := net.Listen("unix", socketPath)
		require.NoError(t, err)
		defer listener.Close()
		t.Setenv("SSH_AUTH_SOCK", socketPath)

		globalConfig := entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig()

		// when
		methods := commands.CollectSSHAuthMethods(globalConfig)

		// then
		assert.NotEmpty(t, methods)
	})
}

// TestDiscoverAndProcess is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestDiscoverAndProcess(t *testing.T) {
	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should complete without error when no providers are configured", func(t *testing.T) {
		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig()
		registry := repositories.NewProviderRegistry()
		commands.SetProviderRegistry(registry)
		commands.SetGitOperations(gitInfra.NewGitOperations(registry))

		// when
		err := commands.DiscoverAndProcess(context.Background(), globalConfig, registry)

		// then
		require.NoError(t, err)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error naming the provider when it cannot be initialized", func(t *testing.T) {
		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig()
		globalConfig.Providers = []entities.ProviderConfig{
			{Type: "nonexistent", Token: "tok", Organizations: []string{"org"}},
		}
		registry := repositories.NewProviderRegistry()

		// when
		err := commands.DiscoverAndProcess(context.Background(), globalConfig, registry)

		// then
		require.ErrorContains(t, err, `failed to initialize provider "nonexistent"`)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error naming every provider when several cannot be initialized", func(t *testing.T) {
		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig()
		globalConfig.Providers = []entities.ProviderConfig{
			{Type: "nonexistent", Token: "tok1", Organizations: []string{"org1"}},
			{Type: "also-invalid", Token: "tok2", Organizations: []string{"org2"}},
		}
		registry := repositories.NewProviderRegistry()
		commands.SetProviderRegistry(registry)
		commands.SetGitOperations(gitInfra.NewGitOperations(registry))

		// when
		err := commands.DiscoverAndProcess(context.Background(), globalConfig, registry)

		// then -- the first provider's failure does not stop the second from being tried
		require.ErrorContains(t, err, `failed to initialize provider "nonexistent"`)
		assert.Contains(t, err.Error(), `failed to initialize provider "also-invalid"`)
	})
}

// repositoryDiscovererStub answers each organization with the repositories, or the error,
// it was given for that organization.
type repositoryDiscovererStub struct {
	repositories map[string][]gitforgeEntities.Repository
	errs         map[string]error
}

func (s *repositoryDiscovererStub) Name() string { return "stub" }

func (s *repositoryDiscovererStub) DiscoverRepositories(
	_ context.Context, org string,
) ([]gitforgeEntities.Repository, error) {
	return s.repositories[org], s.errs[org]
}

// discoveredRepository is a repository discovery reports in org, served from a local path.
func discoveredRepository(org, name, path string) gitforgeEntities.Repository {
	return gitforgeEntities.Repository{Organization: org, Name: name, RemoteURL: path}
}

// discoverFrom returns a configuration whose single provider discovers orgs through
// discoverer, and the registry that provider resolves in.
func discoverFrom(
	discoverer gitforgeEntities.RepositoryDiscoverer, orgs ...string,
) (*entities.GlobalConfig, *repositories.ProviderRegistry) {
	registry := repositories.NewProviderRegistry()
	registry.RegisterDiscoverer("stub", func(string) gitforgeEntities.RepositoryDiscoverer {
		return discoverer
	})
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	globalConfig := entitybuilders.NewGlobalConfigBuilder().
		WithLanguagesConfig(map[string]entities.LanguageConfig{}).
		BuildGlobalConfig()
	globalConfig.Providers = []entities.ProviderConfig{
		{Type: "stub", Token: "fixture-token-placeholder", Organizations: orgs},
	}
	return globalConfig, registry
}

// TestDiscoverAndProcessRepositories is deliberately not parallel: it mutates package-level
// globals that other tests read, and sets HOME.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestDiscoverAndProcessRepositories(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	require.NoError(t, os.WriteFile(
		filepath.Join(fakeHome, ".gitconfig"),
		[]byte("[user]\n\tname = Test User\n\temail = test@test.com\n"),
		0o600,
	))

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should name every failed repository and keep going when another one succeeds", func(t *testing.T) {
		// given -- the repository whose broken fragment went unnoticed for six weeks, one with
		// nothing to release, and a second broken one after it
		discoverer := &repositoryDiscovererStub{repositories: map[string][]gitforgeEntities.Repository{
			"medhub-life": {
				discoveredRepository("medhub-life", ".github-private", createUnparseableRepo(t)),
				discoveredRepository("medhub-life", "healthy", createReleasedRepo(t)),
				discoveredRepository("medhub-life", "also-broken", createUnparseableRepo(t)),
			},
		}}
		globalConfig, registry := discoverFrom(discoverer, "medhub-life")

		// when
		err := commands.DiscoverAndProcess(context.Background(), globalConfig, registry)

		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "medhub-life/.github-private: failed to parse chlog fragment")
		assert.Contains(t, err.Error(), "medhub-life/also-broken: failed to parse chlog fragment")
		assert.Contains(t, err.Error(), `extra text: "; and kept the rest"`)
		assert.NotContains(t, err.Error(), "medhub-life/healthy")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should name the organization and process the next one when its discovery fails", func(t *testing.T) {
		// given
		errDiscovery := errors.New("401 Bad credentials")
		discoverer := &repositoryDiscovererStub{
			errs: map[string]error{"unreachable-org": errDiscovery},
			repositories: map[string][]gitforgeEntities.Repository{
				"next-org": {discoveredRepository("next-org", "broken", createUnparseableRepo(t))},
			},
		}
		globalConfig, registry := discoverFrom(discoverer, "unreachable-org", "next-org")

		// when
		err := commands.DiscoverAndProcess(context.Background(), globalConfig, registry)

		// then
		require.ErrorIs(t, err, errDiscovery)
		assert.Contains(t, err.Error(), `failed to discover repos in "unreachable-org": 401 Bad credentials`)
		assert.Contains(t, err.Error(), "next-org/broken: failed to parse chlog fragment")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return nil when every discovered repository succeeds", func(t *testing.T) {
		// given
		discoverer := &repositoryDiscovererStub{repositories: map[string][]gitforgeEntities.Repository{
			"medhub-life": {
				discoveredRepository("medhub-life", "first", createReleasedRepo(t)),
				discoveredRepository("medhub-life", "second", createReleasedRepo(t)),
			},
		}}
		globalConfig, registry := discoverFrom(discoverer, "medhub-life")

		// when
		err := commands.DiscoverAndProcess(context.Background(), globalConfig, registry)

		// then
		require.NoError(t, err)
	})
}
