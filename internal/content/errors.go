package content

import (
	"errors"
	"fmt"

	"budsdeck/internal/client"
	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
)

// ErrorCopy is a user-facing title and explanation for a failed action.
type ErrorCopy struct {
	Title  string
	Detail string
}

// DescribeError maps any app error to calm, specific user-facing copy.
func DescribeError(err error) ErrorCopy {
	if err == nil {
		return ErrorCopy{}
	}
	var (
		conflict *profile.ConflictError
		notConf  *client.NotConfirmedError
		rej      *protocol.Rejection
		validErr *client.ValidationError
	)
	switch {
	case errors.As(err, &conflict):
		return ErrorCopy{
			Title:  BannerConflictTitle,
			Detail: SwitchTitles(conflict.Blockers) + " must be turned off before " + SwitchCopyFor(conflict.ID).Title + " can be turned on.",
		}
	case errors.As(err, &notConf):
		return ErrorCopy{
			Title:  BannerNotConfirmedTitle,
			Detail: BannerNotConfirmedBody,
		}
	case errors.As(err, &rej):
		detail := fmt.Sprintf("The earbuds answered command %s with code %d. Nothing was changed; the screen shows their last confirmed state.", protocol.OpString(rej.Op), rej.Code)
		if rej.Code == protocol.ResultUnsupported {
			detail = "These earbuds do not support that command on this firmware. Nothing was changed."
		}
		return ErrorCopy{Title: BannerRejectedTitle, Detail: detail}
	case errors.As(err, &validErr):
		return ErrorCopy{Title: BannerConflictTitle, Detail: validErr.Reason}
	default:
		return ErrorCopy{
			Title:  BannerSyncTitle,
			Detail: BannerSyncBody,
		}
	}
}
