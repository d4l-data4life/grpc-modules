package errorinfo_test

import (
	"errors"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"

	researchpillars "github.com/d4l-data4life/grpc-modules/pkg/research-pillars"
	"github.com/d4l-data4life/grpc-modules/pkg/utils/errorinfo"
)

func TestErrorKeepsCodeAndMessage(t *testing.T) {
	err := errorinfo.Error(codes.InvalidArgument, "participant code already used",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PARTICIPANT_CODE_USED)

	st := status.Convert(err)
	if st.Code() != codes.InvalidArgument {
		t.Fatalf("code = %v, want InvalidArgument", st.Code())
	}
	if st.Message() != "participant code already used" {
		t.Fatalf("message = %q", st.Message())
	}
	// err.Error() is what older clients log/forward; it must not change.
	want := "rpc error: code = InvalidArgument desc = participant code already used"
	if err.Error() != want {
		t.Fatalf("err.Error() = %q, want %q", err.Error(), want)
	}
}

func TestParticipantCodeReasonRoundTrip(t *testing.T) {
	for name, value := range researchpillars.ParticipantCodeErrorReason_value {
		reason := researchpillars.ParticipantCodeErrorReason(value)
		if value == 0 {
			continue
		}
		t.Run(name, func(t *testing.T) {
			err := errorinfo.Error(codes.InvalidArgument, "msg", reason)
			got, ok := errorinfo.ParticipantCodeReason(err)
			if !ok || got != reason {
				t.Fatalf("ParticipantCodeReason() = %v, %v; want %v, true", got, ok, reason)
			}
		})
	}
}

func TestParticipantCodeReasonAbsent(t *testing.T) {
	cases := map[string]error{
		"plain status":    status.Error(codes.InvalidArgument, "participant code already used"),
		"non-grpc error":  errors.New("boom"),
		"nil":             nil,
		"other domain":    withInfo(t, &errdetails.ErrorInfo{Reason: "PARTICIPANT_CODE_ERROR_REASON_PARTICIPANT_CODE_USED", Domain: "other"}),
		"unknown reason":  withInfo(t, &errdetails.ErrorInfo{Reason: "SOMETHING_NEW", Domain: errorinfo.Domain}),
		"unspecified":     withInfo(t, &errdetails.ErrorInfo{Reason: "PARTICIPANT_CODE_ERROR_REASON_UNSPECIFIED", Domain: errorinfo.Domain}),
		"non-info detail": withDetail(t, &errdetails.RetryInfo{}),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			if got, ok := errorinfo.ParticipantCodeReason(err); ok {
				t.Fatalf("ParticipantCodeReason() = %v, true; want false", got)
			}
		})
	}
}

func TestClientCode(t *testing.T) {
	want := map[researchpillars.ParticipantCodeErrorReason]string{
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PARTICIPANT_CODE_USED:           "participant_code_used",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PARTICIPANT_CODE_NOT_FOUND:      "participant_code_not_found",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PARTICIPANT_CODE_INVALID_PARAMS: "participant_code_invalid_params",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_ALP_ID_ALREADY_HAS_CODE:         "alp_id_already_has_code",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PROGRAM_NAME_MISSING:            "program_name_missing",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PROGRAM_NOT_FOUND:               "program_not_found",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_PROGRAM_ENDED:                   "program_ended",
		researchpillars.ParticipantCodeErrorReason_PARTICIPANT_CODE_ERROR_REASON_INTERNAL_ERROR:                  "internal_error",
	}
	if len(want) != len(researchpillars.ParticipantCodeErrorReason_value)-1 {
		t.Fatalf("ClientCode cases cover %d reasons, enum has %d", len(want), len(researchpillars.ParticipantCodeErrorReason_value)-1)
	}
	for reason, code := range want {
		if got := errorinfo.ClientCode(reason); got != code {
			t.Errorf("ClientCode(%v) = %q, want %q", reason, got, code)
		}
	}
}

func withInfo(t *testing.T, info *errdetails.ErrorInfo) error {
	t.Helper()
	return withDetail(t, info)
}

func withDetail(t *testing.T, detail protoadapt.MessageV1) error {
	t.Helper()
	st, err := status.New(codes.InvalidArgument, "msg").WithDetails(detail)
	if err != nil {
		t.Fatal(err)
	}
	return st.Err()
}
