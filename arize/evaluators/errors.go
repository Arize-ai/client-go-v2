package evaluators

import "errors"

// ErrNoUpdateFields is returned by Update when no patch fields are set on
// UpdateRequest. Compare with errors.Is.
var ErrNoUpdateFields = errors.New("evaluators: at least one patch field must be provided")

// ErrConflictingVersionConfig is returned by Create and CreateVersion when
// more than one of VersionConfig.Template, Code, Remote, and DecisionJudge is
// set; exactly one is required. Compare with errors.Is.
var ErrConflictingVersionConfig = errors.New("evaluators: VersionConfig.Template, Code, Remote, and DecisionJudge are mutually exclusive; set exactly one")

// ErrConflictingCodeConfig is returned by Create and CreateVersion when both
// CodeConfig.Managed and CodeConfig.Custom are set; exactly one is required.
// Compare with errors.Is.
var ErrConflictingCodeConfig = errors.New("evaluators: CodeConfig.Managed and CodeConfig.Custom are mutually exclusive; set exactly one")

// ErrInvalidDecisionJudgeQuestion is returned when a DecisionJudgeQuestionInput
// sets none or more than one of Boolean, Choice, and Score; exactly one is
// required. Compare with errors.Is.
var ErrInvalidDecisionJudgeQuestion = errors.New("evaluators: DecisionJudgeQuestionInput requires exactly one of Boolean, Choice, or Score")
