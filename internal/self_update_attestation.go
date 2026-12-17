package internal

import "github.com/rios0rios0/cliforge/pkg/selfupdate"

const (
	// releaseSignerWorkflow is the workflow that builds, attests and publishes every release of
	// autobump, which install.sh names SIGNER_WORKFLOW.
	releaseSignerWorkflow = "rios0rios0/pipelines/.github/workflows/go-binary.yaml"
	// attestationBundledSince is the first release that publishes its attestation as
	// attestation.jsonl, which install.sh names BUNDLED_SINCE.
	attestationBundledSince = "3.8.0"
)

// selfUpdateAttestation is how self-update verifies the build provenance of the release it
// installs: with the signer workflow install.sh trusts, and expecting attestation.jsonl from the
// release install.sh expects it from.
func selfUpdateAttestation() selfupdate.AttestationPolicy {
	return selfupdate.AttestationPolicy{
		SignerWorkflow: releaseSignerWorkflow,
		BundledSince:   attestationBundledSince,
	}
}
