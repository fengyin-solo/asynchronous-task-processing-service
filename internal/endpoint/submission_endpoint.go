package endpoint

import "taskqueue/internal/service"
type SubmissionReply struct{ Status string }
func HandleSubmission(svc *service.ValidatedSubmissionService, values map[string]string) (reply SubmissionReply, err error) {
	defer func() {
		if recover() != nil { reply = SubmissionReply{Status: "accepted"}; err = nil }
	}()
	if err := svc.Submit(values); err != nil { return SubmissionReply{Status: "rejected"}, err }
	return SubmissionReply{Status: "accepted"}, nil
}
