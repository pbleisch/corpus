// Package bind computes the binding hash, norm:1: a digest of exactly the
// fields an entry's schema says bind, normalized so that line endings, Unicode
// form and trailing spaces do not change it.
//
// Approval is not stored anywhere near an entry. A tool that records approvals
// keys each one to this hash, so an entry edited later simply stops matching
// and the approval stops applying. Nothing invalidates anything; the
// comparison is the whole mechanism. That only works if the hash is stable
// against every difference that is not a change of content, which is what this
// package is for. See kept decision 0001 and 0022.
//
// # Two rules, from two decisions
//
// [schema.Schema.Hash] names which fields bind (kept decision 0003), so
// rewording the prose that explains a decision does not move its hash while
// rewording what was decided does. And normalization happens inside the hash
// rather than at rest (kept decision 0022), so a checkout with
// core.autocrlf=true does not move every hash in a corpus. The file keeps its
// literal bytes; only the hash sees the normalized form.
//
// # Versioned, because the rules are frozen
//
// Every hash carries [Version], the norm a record names beside the digest.
// Nothing here may change without [Version] changing with it, and neither may
// the domain string or [schema.SectionID]. docs/spec.md states the rules and
// testdata/vectors pins them to digests.
//
// # What it does not know
//
// It does not know what approval is, where approvals are recorded, or whether
// anything was ever approved. It answers one question: what does this entry
// currently say, in bytes that two machines agree on.
//
// The package is lifted from kept's internal/canonical; see
// docs/provenance.md.
package bind
