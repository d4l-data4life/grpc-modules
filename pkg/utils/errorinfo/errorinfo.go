// Package errorinfo attaches and reads machine-readable error reasons
// (google.rpc.ErrorInfo) on gRPC statuses returned by research-pillars.
//
// The reason never replaces the gRPC code or message: it is an additive detail,
// so clients that ignore details keep working unchanged.
package errorinfo

import (
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	researchpillars "github.com/d4l-data4life/grpc-modules/pkg/research-pillars"
)

// Domain is the google.rpc.ErrorInfo domain used by research-pillars.
const Domain = "research-pillars"

// Error returns a gRPC status error with the given code and message and the
// reason attached as google.rpc.ErrorInfo. If the detail cannot be attached,
// the plain status error (same code and message) is returned.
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

// ParticipantCodeReason returns the participant-code reason attached to err by
// research-pillars. ok is false when err carries no such reason (e.g. older
// research-pillars versions or a non-gRPC error).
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

// ClientCode returns the reason in the lower snake case form exposed to HTTP
// clients, e.g. PARTICIPANT_CODE_USED -> "participant_code_used".
func ClientCode(reason researchpillars.ParticipantCodeErrorReason) string {
	return strings.ToLower(reason.String())
}
