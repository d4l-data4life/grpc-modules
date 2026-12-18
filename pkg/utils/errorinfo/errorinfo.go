// Package errorinfo attaches and reads participant-code error reasons as google.rpc.ErrorInfo.
package errorinfo

import (
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	researchpillars "github.com/d4l-data4life/grpc-modules/pkg/research-pillars"
)

const Domain = "research-pillars"

func Error(code codes.Code, msg string, reason researchpillars.ParticipantCodeErrorReason) error {
	st := status.New(code, msg)
	withDetails, err := st.WithDetails(&errdetails.ErrorInfo{
		Reason: reason.String(),
		Domain: Domain,
	})
	if err != nil {
		return st.Err()
	}
	return withDetails.Err()
}

// ParticipantCodeReason returns the reason attached to err; ok is false when there is none.
func ParticipantCodeReason(err error) (reason researchpillars.ParticipantCodeErrorReason, ok bool) {
	st, isStatus := status.FromError(err)
	if !isStatus || st == nil {
		return researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_UNSPECIFIED, false
	}
	for _, detail := range st.Details() {
		info, isInfo := detail.(*errdetails.ErrorInfo)
		if !isInfo || info.GetDomain() != Domain {
			continue
		}
		value, known := researchpillars.ParticipantCodeErrorReason_value[info.GetReason()]
		if !known || value == 0 {
			continue
		}
		return researchpillars.ParticipantCodeErrorReason(value), true
	}
	return researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_UNSPECIFIED, false
}

const reasonPrefix = "PARTICIPANT_CODE_ERROR_REASON_"

// ClientCode returns the reason as HTTP clients see it, e.g. "participant_code_used".
func ClientCode(reason researchpillars.ParticipantCodeErrorReason) string {
	return strings.ToLower(strings.TrimPrefix(reason.String(), reasonPrefix))
}
