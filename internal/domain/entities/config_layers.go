package entities

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	logger "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"

	configEntities "github.com/rios0rios0/gitforge/v4/pkg/config/domain/entities"
)

// The four configuration layers, in the order they are applied. Each one overrides only
// the keys its document declares. These strings are the vocabulary the README, CLAUDE.md
// and every log line use, so a message an operator sees can be traced back to the
// document that produced it.
const (
	LayerBuiltInDefaults   = "built-in defaults"
	LayerPublishedDefaults = "published defaults"
	LayerOperatorConfig    = "operator configuration"
	LayerProjectConfig     = "project configuration"
)

// LayerScope selects a layer's decode target, and with it the set of keys the layer is
// able to express at all.
type LayerScope int

const (
	// ScopeOperator decodes into GlobalConfig and may set every key, including
	// credentials, providers, the project list and the bump branch prefix. Only the file
	// the operator named with -c, or the one found in their home directory, gets it.
	ScopeOperator LayerScope = iota

	// ScopeRestricted decodes into RestrictedConfig, which has no field for a credential,
	// for providers, for projects or for the branch prefix. AutoBump's own shipped
	// defaults, the copy fetched from DefaultConfigURL and the .autobump.yaml inside the
	// repository being released all use it: none of the three is the operator speaking,
	// so none of them needs to be able to name a token or aim a branch deletion.
	//
	// The scope is what a layer may *say*, not how far it is trusted, and those are not
	// the same question. `refresh` is the one key where they come apart: acceptRefresh
	// honours it from the repository's own file and not from the fetched defaults, both
	// of which decode through this scope. See its comment for why.
	ScopeRestricted
)

// ConfigLayer is one configuration source, already read into memory.
//
// Reading is deliberately somebody else's job. A layer is bytes, so the whole folding
// engine is testable without a file, a home directory or a network.
type ConfigLayer struct {
	// Name is the layer's place in the chain, one of the Layer* constants above.
	Name string

	// Origin is the path or URL the bytes came from, for logs and errors. It is empty
	// for the built-in defaults, which have no location an operator could look at.
	Origin string

	Data  []byte
	Scope LayerScope

	// Strict makes a key the schema does not know an error rather than a silently
	// ignored line. True for the documents this repository owns and for the operator's
	// own file, where a typo is a mistake worth hearing about; false for anything
	// fetched, which a newer release may have widened.
	Strict bool

	// Optional downgrades a decode failure to a warning and skips the layer, so a
	// document nobody wrote -- or a remote nobody can reach -- cannot stop a run.
	Optional bool
}

// describe names a layer the way a log line should: the layer's role, and where it came
// from when that is somewhere an operator can go and look.
func (l ConfigLayer) describe() string {
	if l.Origin == "" {
		return l.Name
	}
	return fmt.Sprintf("%s (%s)", l.Name, l.Origin)
}

// ResolveGlobalConfig folds the layers in order and finalises the result.
//
// Finalisation -- reading a token out of a file, expanding "~", resolving provider
// tokens, applying the environment fallbacks -- runs once, over the finished
// configuration. It cannot live inside ApplyLayer: a token path set by one layer and
// overridden by the next would otherwise be read from disk on the way past.
func ResolveGlobalConfig(layers []ConfigLayer) (*GlobalConfig, error) {
	config := &GlobalConfig{} //nolint:exhaustruct // every field is filled by the layers

	for _, layer := range layers {
		next, err := ApplyLayer(config, layer)
		if err != nil {
			if !layer.Optional {
				return nil, err
			}
			logger.Warnf("Ignoring the %s: %v", layer.describe(), err)
			continue
		}
		config = next
	}

	FinalizeGlobalConfig(config)

	return config, nil
}

// ApplyLayer folds one layer onto config and returns the result. config is not mutated.
//
// It is exported because the layers do not all arrive at the same time: the three
// operator-facing layers resolve before any repository is touched, while a project's own
// file only exists once the repository has been cloned.
func ApplyLayer(config *GlobalConfig, layer ConfigLayer) (*GlobalConfig, error) {
	if err := auditRemovedKeys(layer); err != nil {
		return nil, err
	}

	if layer.Scope == ScopeRestricted {
		return applyRestrictedLayer(config, layer)
	}

	return applyOperatorLayer(config, layer)
}

// applyOperatorLayer decodes a layer straight onto the accumulated configuration.
//
// Decoding a document into a *non-zero* struct sets only the keys the document carries
// and leaves every other field exactly as the layers before it left it -- which is the
// layering, for free, for every scalar, pointer and slice, and is why no field has to
// become a pointer for an explicit "false" to stay distinguishable from an omission.
//
// A map is the one exception. yaml.v3 decodes each map value into a fresh zero element,
// so a language this layer names would *replace* the inherited one rather than merge
// with it. Emptying the field before the decode and merging afterwards is what keeps
// MergeLanguagesConfig's rules -- version files matched by path, extensions appended and
// de-duplicated -- in force across layers rather than only within one.
func applyOperatorLayer(config *GlobalConfig, layer ConfigLayer) (*GlobalConfig, error) {
	// A shallow copy is a real copy here: yaml.v3 replaces a slice and a map wholesale
	// rather than writing through them, so nothing the decode does can reach the
	// configuration this layer is being folded onto. That is what lets an optional layer
	// fail halfway without leaving a half-applied configuration behind.
	next := *config

	inherited := config.LanguagesConfig
	next.LanguagesConfig = nil

	decoder := yaml.NewDecoder(bytes.NewReader(layer.Data))
	decoder.KnownFields(layer.Strict)

	// A document that is nothing but comments -- which every commented example is, and
	// which the shipped defaults nearly are -- reports io.EOF rather than decoding
	// nothing. That is a layer with nothing to say, not a broken one.
	if err := decoder.Decode(&next); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("failed to decode the %s: %w", layer.describe(), err)
	}

	next.LanguagesConfig = MergeLanguagesConfig(inherited, next.LanguagesConfig)
	next.refreshVetoed = resolveRefreshVeto(config.refreshVetoed, next.Refresh, layer.Data)

	return &next, nil
}

// resolveRefreshVeto reports whether an operator has said no to the refresh.
//
// It reads the raw document rather than the decoded value because the two answer
// different questions: `next.Refresh` after a decode may be false because *this* layer
// said so, or because an earlier one did and this document is silent. Only the key's
// presence distinguishes them, and only an explicit false is a veto -- an operator who
// writes `refresh: true` is opting in, not forbidding anything, and one who writes
// nothing has expressed no opinion for a repository to override.
//
// A later operator-scope document can lift a veto an earlier one set, which is the same
// last-writer-wins rule every other key follows within this scope.
func resolveRefreshVeto(inherited bool, refresh *bool, data []byte) bool {
	if !slices.Contains(topLevelKeys(data), "refresh") {
		return inherited
	}

	return refresh != nil && !*refresh
}

// applyRestrictedLayer decodes a layer through the narrower schema, so the keys it is not
// allowed to set have nowhere to land.
func applyRestrictedLayer(config *GlobalConfig, layer ConfigLayer) (*GlobalConfig, error) {
	restricted, err := decodeRestricted(layer)
	if err != nil {
		return nil, err
	}

	return restricted.applyTo(config, layer), nil
}

// decodeRestricted reads a layer through RestrictedConfig and reports the operator-only
// keys it tried to set.
func decodeRestricted(layer ConfigLayer) (RestrictedConfig, error) {
	var restricted RestrictedConfig //nolint:exhaustruct // the document decides what is set

	// Strict only where the document is one this repository owns. The point of
	// RestrictedConfig is that it has no field for the keys a restricted layer may not set,
	// so strict decoding of a fetched or repository-supplied document would turn "AutoBump
	// ignored your providers block" into "AutoBump refused to run".
	decoder := yaml.NewDecoder(bytes.NewReader(layer.Data))
	decoder.KnownFields(layer.Strict)

	if err := decoder.Decode(&restricted); err != nil && !errors.Is(err, io.EOF) {
		return restricted, fmt.Errorf("failed to decode the %s: %w", layer.describe(), err)
	}

	warnOperatorOnlyKeys(layer)

	return restricted, nil
}

// ApplyProjectLayer folds the repository's own configuration onto both the accumulated
// configuration and the project entry being released, returning the new configuration and
// leaving the one it was given untouched.
//
// The project entry needs its own pass because the resolvers consult it first. Only what
// *this document* declares is carried across: reading the folded configuration instead
// would let the operator's own global default overwrite the `projects[]` entry they wrote
// beside it, which is the opposite of the precedence everything else follows.
func ApplyProjectLayer(
	config *GlobalConfig, projectConfig *ProjectConfig, layer ConfigLayer,
) (*GlobalConfig, error) {
	if err := auditRemovedKeys(layer); err != nil {
		return nil, err
	}

	restricted, err := decodeRestricted(layer)
	if err != nil {
		return nil, err
	}

	if projectConfig != nil {
		restricted.applyToProject(projectConfig, config.refreshVetoed)
	}

	return restricted.applyTo(config, layer), nil
}

// applyToProject carries what the repository declared onto the project entry, so the
// repository's own file wins over the operator's `projects[]` entry for the settings both
// can express. Language is not among them: it is detected, or given with -l, never
// configured here.
func (r RestrictedConfig) applyToProject(projectConfig *ProjectConfig, refreshVetoed bool) {
	if r.ChangelogPath != "" {
		projectConfig.ChangelogPath = r.ChangelogPath
	}
	if r.Versioning != "" {
		projectConfig.Versioning = r.Versioning
	}
	if r.DetectChlog != nil {
		projectConfig.DetectChlog = r.DetectChlog
	}
	// Both directions, unless the operator has forbidden the on direction. This
	// function is reached only from ApplyProjectLayer, so the document being folded
	// here is always the repository's own .autobump.yaml -- the one layer
	// acceptRefresh trusts to start a package manager. See its comment.
	//
	// The veto has to be applied here as well as in applyTo, and this is the copy
	// that decides: RefreshEnabled consults projectConfig.Refresh *before* either
	// field on GlobalConfig, so a veto enforced only there would be read past.
	if r.Refresh != nil && (!refreshVetoed || !*r.Refresh) {
		projectConfig.Refresh = r.Refresh
	}
	// The opt-out is carried from here and from nowhere else, for the same reason: this is
	// the one fold that is always the repository's own file. The reason reaches a log line
	// verbatim, so its whitespace is collapsed -- a newline inside it would otherwise print
	// a line of its own that reads as if AutoBump had written it.
	if r.Skip {
		projectConfig.skip = true
		projectConfig.skipReason = strings.Join(strings.Fields(r.Reason), " ")
	}
	// Recorded apart from the merged languages for the fork modes, which rewrite only what
	// the repository itself declared. See ProjectConfig.declaredVersionFiles.
	for language, override := range r.LanguagesConfig {
		if len(override.VersionFiles) == 0 {
			continue
		}
		if projectConfig.declaredVersionFiles == nil {
			projectConfig.declaredVersionFiles = make(map[string][]VersionFile, len(r.LanguagesConfig))
		}
		projectConfig.declaredVersionFiles[language] = slices.Clone(override.VersionFiles)
	}
}

// RestrictedConfig is what a configuration layer that is not the operator's own may say.
//
// It is a separate struct rather than a filter over GlobalConfig because a struct with no
// field for a key is not a check that can be got round. A `providers:` block in a
// repository's .autobump.yaml has nowhere to land, whatever a later reader of this file
// believes about when the filtering happens or whether it was called.
//
// The booleans are pointers so that "absent" and "false" stay distinguishable, which is
// what lets a layer turn an inherited default *off* rather than only confirm it.
type RestrictedConfig struct {
	LanguagesConfig      map[string]LanguageConfig `yaml:"languages"`
	Refresh              *bool                     `yaml:"refresh"`
	DetectChlog          *bool                     `yaml:"detect_chlog"`
	CleanupStaleBranches *bool                     `yaml:"cleanup_stale_branches"`
	ExcludeForks         *bool                     `yaml:"exclude_forks"`
	ExcludeArchived      *bool                     `yaml:"exclude_archived"`
	ChangelogPath        string                    `yaml:"changelog_path"`
	Versioning           string                    `yaml:"versioning"`

	// Reason and Skip are the repository's opt-out. Every restricted layer decodes them,
	// because the schema is shared, but only applyToProject carries them anywhere:
	// GlobalConfig has no field for them, so applyTo -- the fold every restricted layer
	// takes -- can only warn when a layer other than the repository's own tried. A plain
	// bool is enough: no other layer can set a skip, so there is no inherited one for an
	// explicit `false` to turn off.
	Reason string `yaml:"reason"`
	Skip   bool   `yaml:"skip"`
}

// applyTo folds the restricted layer onto config, returning a copy.
func (r RestrictedConfig) applyTo(config *GlobalConfig, layer ConfigLayer) *GlobalConfig {
	next := *config

	layerName := layer.describe()
	fromProject := layer.Name == LayerProjectConfig

	if r.ChangelogPath != "" {
		next.ChangelogPath = r.ChangelogPath
	}
	if r.Versioning != "" {
		next.Versioning = r.Versioning
	}
	if acceptRefresh(r.Refresh, layerName, "refresh", fromProject, config.refreshVetoed) {
		next.Refresh = r.Refresh
	}
	if acceptSwitchOff(
		r.CleanupStaleBranches, layerName, "cleanup_stale_branches", reasonCleanupSwitch,
	) {
		next.CleanupStaleBranches = r.CleanupStaleBranches
	}
	if r.DetectChlog != nil {
		next.DetectChlog = r.DetectChlog
	}
	if r.ExcludeForks != nil {
		next.ExcludeForks = *r.ExcludeForks
	}
	if r.ExcludeArchived != nil {
		next.ExcludeArchived = *r.ExcludeArchived
	}
	// A skip is a repository speaking for itself. Honoured from the defaults, shipped or
	// fetched, it would stop every release the run reaches at once, and the published copy
	// is a document nobody running AutoBump wrote.
	if r.Skip && !fromProject {
		logger.Warnf("Ignoring %q from the %s: %s", "skip", layerName, reasonSkipScope)
	}

	next.LanguagesConfig = MergeLanguagesConfig(
		config.LanguagesConfig,
		sanitizeRestrictedLanguages(
			r.LanguagesConfig, layerName, fromProject, config.refreshVetoed,
		),
	)

	return &next
}

const (
	// Reached by the built-in defaults and by the copy fetched from DefaultConfigURL,
	// so the wording names neither: one ships inside the binary and the other arrives
	// over the network, and what they have in common is that the repository being
	// released did not write either of them.
	reasonNonProjectExecution = "it starts a package manager, and only the operator or " +
		"the repository's own committed configuration may decide that"
	reasonCleanupSwitch = "it deletes remote branches and closes their pull requests, and " +
		"--skip-cleanup is applied before this layer, so honouring it would override the flag"
	reasonSkipScope = "only a repository's own .autobump.yaml may take that repository " +
		"out of a release"
)

// acceptSwitchOff reports whether a restricted layer's toggle may be honoured.
//
// The switch it still governs is destructive, so a layer that is not the operator's may turn
// it *off* and never on. Off is safe in a way on is not: it can only ever remove an action.
//
// `refresh` used to be judged here too. It is now acceptRefresh's, which draws the line
// between the restricted layers instead of across all of them.
func acceptSwitchOff(value *bool, layerName, key, reason string) bool {
	if value == nil {
		return false
	}
	if !*value {
		return true
	}

	logger.Warnf("Ignoring %q: %s from the %s can only turn it off, not on: %s",
		key, key, layerName, reason)

	return false
}

// acceptRefresh reports whether a restricted layer's `refresh` toggle may be honoured.
//
// Off is honoured from any layer: it can only ever remove an action. On is honoured from
// the repository's own .autobump.yaml and from no other restricted layer.
//
// The distinction the older rule missed is that "restricted" was never one population.
// The published defaults arrive over the network from a document nobody in the room wrote,
// and letting those start a package manager is a remote party choosing to execute. A
// project's file is not that: it is committed and reviewed in the repository being
// released, and every release already runs the package manager that repository names -- so
// a refresh it asks for is the repository describing its own build.
//
// What made `refresh_commands` untrusted was owning the argv, and that has not come back:
// AutoBump still owns the command, and the recipes still suppress the hooks a cloned
// repository could otherwise reach through it -- pnpm's `.pnpmfile.cjs`, Yarn Berry's
// `yarnPath`, npm's lifecycle scripts. This decides only *whether* one runs.
//
// The veto is the `vetoed` argument, and it exists because the layer order alone does not
// supply one: the repository's file is folded *after* the operator's, so an operator's
// `refresh: false` would otherwise simply be overwritten -- and RefreshEnabled reads the
// project entry before either field on GlobalConfig, so it would not even be consulted.
// resolveRefreshVeto records an explicit operator `false` separately for that reason, and
// this function refuses a project enable against it. Silence is not a veto: an operator who
// never wrote the key has expressed no opinion, and the repository may enable its own
// refresh, which is the point of the feature.
//
// That asymmetry matters most in discovery mode. With `projects:` an operator names each
// repository; with `providers:` they name an org and AutoBump releases whatever the API
// returns, so anyone able to land a config file in any discovered repository can turn this
// on for them. An operator who does not want that writes `refresh: false` once and enables
// it per repository instead.
func acceptRefresh(value *bool, layerName, key string, fromProject, vetoed bool) bool {
	if value == nil {
		return false
	}
	if !*value {
		return true
	}

	if fromProject {
		if !vetoed {
			return true
		}

		logger.Warnf(
			"Ignoring %q: the operator's configuration sets `refresh: false`, and %s "+
				"in the %s cannot overturn it",
			key, key, layerName,
		)

		return false
	}

	logger.Warnf(
		"Ignoring %q: %s from the %s can only turn it off, not on: %s",
		key, key, layerName, reasonNonProjectExecution,
	)

	return false
}

// sanitizeRestrictedLanguages applies the same rule to the per-language refresh: any
// restricted layer may switch one off, and the project's own file may switch one on.
func sanitizeRestrictedLanguages(
	overrides map[string]LanguageConfig, layerName string, fromProject, vetoed bool,
) map[string]LanguageConfig {
	if len(overrides) == 0 {
		return overrides
	}

	sanitized := make(map[string]LanguageConfig, len(overrides))
	for language, override := range overrides {
		if !acceptRefresh(
			override.Refresh, layerName, "languages."+language+".refresh",
			fromProject, vetoed,
		) {
			override.Refresh = nil
		}
		sanitized[language] = override
	}

	return sanitized
}

const (
	reasonCredential = "credentials are the operator's to configure and are never read " +
		"from a repository or from the network"
	reasonDiscovery = "which repositories to release is the operator's to configure"
	reasonDeletion  = "the branch prefix decides which branches stale-branch cleanup " +
		"deletes, so it is the operator's alone to set"
)

// operatorOnlyKeys names the top-level keys a restricted layer may write and AutoBump
// will never honour. RestrictedConfig has no field for any of them, so this table changes
// nothing about what is decoded: it exists so that a document which tried is answered out
// loud rather than having the setting silently do nothing.
//
//nolint:gochecknoglobals // read-only lookup table
var operatorOnlyKeys = map[string]string{
	"providers":                 reasonDiscovery,
	"projects":                  reasonDiscovery,
	"bump_branch_prefix":        reasonDeletion,
	"gitlab_access_token":       reasonCredential,
	"github_access_token":       reasonCredential,
	"azure_devops_access_token": reasonCredential,
	"gitlab_ci_job_token":       reasonCredential,
	"gpg_key_path":              reasonCredential,
	"gpg_key_passphrase":        reasonCredential,
	"ssh_key_path":              reasonCredential,
	"ssh_key_passphrase":        reasonCredential,
	"ssh_auth_sock":             reasonCredential,
}

// removedKeys maps a key AutoBump no longer understands to the migration it needs. It is
// consulted before a layer is decoded, so an operator meets the instruction rather than
// yaml.v3's "field not found in type".
//
//nolint:gochecknoglobals // read-only lookup table
var removedKeys = map[string]string{
	"refresh_commands": "`refresh_commands` was removed in 3.0.0. AutoBump now owns the " +
		"command and a configuration only says whether to run it: replace the block with " +
		"`refresh: true`, at the top level or under the language",
}

// ErrRemovedConfigKey is returned when a layer the operator wrote carries a key that no
// longer exists.
var ErrRemovedConfigKey = errors.New("removed configuration key")

// warnOperatorOnlyKeys reports the operator-only keys a restricted layer tried to set.
func warnOperatorOnlyKeys(layer ConfigLayer) {
	for _, key := range topLevelKeys(layer.Data) {
		if reason, rejected := operatorOnlyKeys[key]; rejected {
			logger.Warnf(
				"Ignoring %q from the %s: %s", key, layer.describe(), reason,
			)
		}
	}
}

// auditRemovedKeys answers a layer that carries a key AutoBump has dropped. A layer the
// operator wrote gets an error, because a strict decode would fail on it anyway and a
// useless message is worse than a useful one; any other layer gets a warning and keeps
// going, which is what a repository's own file has always got.
func auditRemovedKeys(layer ConfigLayer) error {
	for _, key := range removedKeysIn(layer.Data) {
		migration := removedKeys[key]
		if layer.Scope == ScopeOperator {
			return fmt.Errorf("%w in the %s: %s", ErrRemovedConfigKey, layer.describe(), migration)
		}
		logger.Warnf("Ignoring %q in the %s: %s", key, layer.describe(), migration)
	}

	return nil
}

// removedKeysIn finds every removed key in the document, at the top level and under each
// language. `refresh_commands` was only ever a language field, so a scan of the top level
// alone would miss every real occurrence.
func removedKeysIn(data []byte) []string {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		// A document that does not parse is the decoder's problem to report, with its
		// line number. There is nothing useful to say about its keys.
		return nil
	}

	found := make([]string, 0)
	seen := make(map[string]struct{})

	collect := func(node *yaml.Node) {
		for i := 0; i+1 < len(node.Content); i += mappingStride {
			key := node.Content[i].Value
			if _, removed := removedKeys[key]; !removed {
				continue
			}
			if _, already := seen[key]; already {
				continue
			}
			seen[key] = struct{}{}
			found = append(found, key)
		}
	}

	root := documentMapping(&document)
	if root == nil {
		return nil
	}
	collect(root)

	for i := 0; i+1 < len(root.Content); i += mappingStride {
		if root.Content[i].Value != "languages" {
			continue
		}
		languages := root.Content[i+1]
		if languages.Kind != yaml.MappingNode {
			continue
		}
		for j := 1; j < len(languages.Content); j += mappingStride {
			if languages.Content[j].Kind == yaml.MappingNode {
				collect(languages.Content[j])
			}
		}
	}

	return found
}

// topLevelKeys returns the document's top-level mapping keys, or nothing when the
// document is empty or is not a mapping.
func topLevelKeys(data []byte) []string {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil
	}

	root := documentMapping(&document)
	if root == nil {
		return nil
	}

	keys := make([]string, 0, len(root.Content)/mappingStride)
	for i := 0; i < len(root.Content); i += mappingStride {
		keys = append(keys, root.Content[i].Value)
	}

	return keys
}

// mappingStride is how far apart a YAML mapping's keys are in Node.Content, which
// interleaves keys and values.
const mappingStride = 2

// documentMapping unwraps a decoded document down to its root mapping, or nil when there
// is not one -- an empty file, or a document whose root is a scalar or a sequence.
func documentMapping(document *yaml.Node) *yaml.Node {
	node := document
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return nil
		}
		node = node.Content[0]
	}
	if node.Kind != yaml.MappingNode {
		return nil
	}

	return node
}

// FinalizeGlobalConfig applies the resolution steps that belong to the finished
// configuration rather than to any one layer: a project name derived from its path,
// credentials resolved, "~" expanded, and the environment consulted where a value is
// still empty.
//
// Every access token -- the three top-level ones and each `providers[].token` -- goes
// through gitforge's ResolveToken, so one rule covers them all: `${ENV_VAR}` references
// are expanded (an unset variable is logged and becomes empty), and a result that names
// an existing file is replaced by the file's trimmed content.
//
// Expanding is safe here only because a credential can come from nowhere but the
// operator's own configuration: RestrictedConfig has no field for one, so a reference is
// always the operator's file asking for the operator's environment. Never expand a key a
// restricted layer can set, or a repository's .autobump.yaml could copy any of the
// operator's variables into a request or a log line.
//
// The passphrases are deliberately not expanded, and go through handleTokenFile, which
// only reads a file and never logs a value it could not read as one, since that value
// may be the passphrase itself. A passphrase is free text a person chose, and `$` or
// `${...}` is legitimate in one: expanding it would silently change a passphrase that
// works today, and the warning for an unset variable would write part of it to the log.
// A token cannot contain `${`, since every forge issues tokens from a fixed alphabet, so
// the expansion changes no token that worked before. GPG_PASSPHRASE, below, is how the
// environment supplies the GPG passphrase.
func FinalizeGlobalConfig(config *GlobalConfig) {
	for i := range config.Projects {
		if config.Projects[i].Name == "" {
			basename := path.Base(config.Projects[i].Path)
			config.Projects[i].Name = strings.TrimSuffix(basename, ".git")
		}
	}

	handleTokenFile("gpg_key_passphrase", &config.GpgKeyPassphrase)
	handleTokenFile("ssh_key_passphrase", &config.SSHKeyPassphrase)

	config.GitLabAccessToken = configEntities.ResolveToken(config.GitLabAccessToken)
	config.AzureDevOpsAccessToken = configEntities.ResolveToken(config.AzureDevOpsAccessToken)
	config.GitHubAccessToken = configEntities.ResolveToken(config.GitHubAccessToken)

	expandHome(&config.SSHKeyPath)
	expandHome(&config.SSHAuthSock)

	for i := range config.Providers {
		config.Providers[i].Token = config.Providers[i].ResolveToken()
	}

	config.GitLabCIJobToken = os.Getenv("CI_JOB_TOKEN")
	config.GitLabCIServerHost = ""
	if config.GitLabCIJobToken != "" {
		config.GitLabCIServerHost = gitLabCIServerHostForJobToken()
	}

	if config.GpgKeyPassphrase == "" {
		config.GpgKeyPassphrase = os.Getenv("GPG_PASSPHRASE")
	}
}

// errNoGitLabCIServerHostReader is why CI_JOB_TOKEN is withheld when no reader of
// the job's server was installed (SetGitLabCIServerHostReader).
var errNoGitLabCIServerHostReader = errors.New("no reader of the GitLab server a CI job runs on is installed")

// gitLabCIServerHostReader returns the host of the GitLab server a GitLab CI job
// runs on; set once at startup by SetGitLabCIServerHostReader.
var gitLabCIServerHostReader func() (string, error) //nolint:gochecknoglobals // set once at startup

// SetGitLabCIServerHostReader sets what FinalizeGlobalConfig asks for the GitLab
// server a CI job runs on, the one that issued CI_JOB_TOKEN: the application
// installs gitforge's GitLabCIServerHost, which reads only the job's own
// CI_SERVER_* variables and fails when they are missing, unreadable or disagree.
// Left unset, no server is known and the job token is withheld everywhere, so a
// missing installation fails closed.
func SetGitLabCIServerHostReader(read func() (string, error)) {
	gitLabCIServerHostReader = read
}

// gitLabCIServerHostForJobToken reads the GitLab server the CI job runs on, or ""
// when it cannot be known, and says what that means for CI_JOB_TOKEN.
func gitLabCIServerHostForJobToken() string {
	read := gitLabCIServerHostReader
	if read == nil {
		read = func() (string, error) { return "", errNoGitLabCIServerHostReader }
	}
	host, err := read()
	if err != nil {
		logger.Infof("not using CI_JOB_TOKEN: %v", err)
		return ""
	}
	if !strings.EqualFold(host, gitlabAPIHost) {
		logger.Infof("CI_JOB_TOKEN belongs to the GitLab server %s: git operations there use it, "+
			"the GitLab API at %s does not", host, gitlabAPIHost)
	}
	return host
}

// gitlabAPIHost is the host of the only GitLab API AutoBump calls.
const gitlabAPIHost = "gitlab.com"
