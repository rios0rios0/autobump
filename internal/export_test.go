package internal

import "github.com/rios0rios0/cliforge/pkg/selfupdate"

// SelfUpdateAttestation exposes selfUpdateAttestation to the external test package.
func SelfUpdateAttestation() selfupdate.AttestationPolicy { return selfUpdateAttestation() }
