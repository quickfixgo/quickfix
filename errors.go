// Copyright (c) quickfixengine.org  All rights reserved.
//
// This file may be distributed under the terms of the quickfixengine.org
// license as defined by quickfixengine.org and appearing in the file
// LICENSE included in the packaging of this file.
//
// This file is provided AS IS with NO WARRANTY OF ANY KIND, INCLUDING
// THE WARRANTY OF DESIGN, MERCHANTABILITY AND FITNESS FOR A
// PARTICULAR PURPOSE.
//
// See http://www.quickfixengine.org/LICENSE for licensing information.
//
// Contact ask@quickfixengine.org if any conditions of this licensing
// are not clear to you.

package quickfix

import (
	"errors"
	"fmt"
)

// ErrDoNotSend is a convenience error to indicate a DoNotSend in ToApp.
var ErrDoNotSend = errors.New("Do Not Send")

// rejectReason enum values.
const (
	// RejectReasonInvalidTagNumber indicates that a FIX message contains a tag that is not defined in the loaded XML dictionary.
	RejectReasonInvalidTagNumber = 0
	// RejectReasonRequiredTagMissing indicates that a FIX message is missing a tag that is required per the loaded XML dictionary.
	RejectReasonRequiredTagMissing = 1
	// RejectReasonTagNotDefinedForThisMessageType indicates that a FIX message contains a tag that is not defined for its message type.
	RejectReasonTagNotDefinedForThisMessageType = 2
	// RejectReasonUnsupportedMessageType indicates that a FIX message has a MsgType this session does not support.
	RejectReasonUnsupportedMessageType = 3
	// RejectReasonTagSpecifiedWithoutAValue indicates that a FIX message contains a tag with an empty value.
	RejectReasonTagSpecifiedWithoutAValue = 4
	// RejectReasonValueIsIncorrect indicates that a FIX message contains a tag whose value is invalid or out-of-range for that tag.
	RejectReasonValueIsIncorrect = 5
	// RejectReasonConditionallyRequiredFieldMissing indicates that a FIX message is missing a field required by the message's conditional rules.
	RejectReasonConditionallyRequiredFieldMissing = 5
	// RejectReasonIncorrectDataFormatForValue indicates that a FIX message contains a tag whose value does not match the data format for its type.
	RejectReasonIncorrectDataFormatForValue = 6
	// RejectReasonCompIDProblem indicates that a FIX message has a CompID value (e.g. SenderCompID, TargetCompID, etc.) is somehow invalid.
	RejectReasonCompIDProblem = 9
	// RejectReasonSendingTimeAccuracyProblem indicates that a FIX message's SendingTime is outside the allowed window from the local time.
	RejectReasonSendingTimeAccuracyProblem = 10
	// RejectReasonInvalidMsgType indicates that a FIX message has a MsgType that is not valid.
	RejectReasonInvalidMsgType = 11
	// RejectReasonTagAppearsMoreThanOnce indicates that a FIX message contains the same tag more than once in the body fields or within a repeating group member.
	RejectReasonTagAppearsMoreThanOnce = 13
	// RejectReasonTagSpecifiedOutOfRequiredOrder indicates that a FIX message's tags are not in the order the dictionary requires.
	RejectReasonTagSpecifiedOutOfRequiredOrder = 14
	// RejectReasonRepeatingGroupFieldsOutOfOrder indicates that the fields in a repeating group are not in the order the dictionary requires.
	RejectReasonRepeatingGroupFieldsOutOfOrder = 15
	// RejectReasonIncorrectNumInGroupCountForRepeatingGroup indicates that the NumInGroup count for a repeating group does not match the number of group entries.
	RejectReasonIncorrectNumInGroupCountForRepeatingGroup = 16
)

// MessageRejectError is a type of error that can correlate to a message reject.
type MessageRejectError interface {
	error

	// RejectReason, tag 373 for session rejects, tag 380 for business rejects.
	RejectReason() int
	BusinessRejectRefID() string
	RefTagID() *Tag
	IsBusinessReject() bool
}

// RejectLogon indicates the application is rejecting permission to logon. Implements MessageRejectError.
type RejectLogon struct {
	Text string
}

func (e RejectLogon) Error() string { return e.Text }

// RefTagID implements MessageRejectError.
func (RejectLogon) RefTagID() *Tag { return nil }

// RejectReason implements MessageRejectError.
func (RejectLogon) RejectReason() int { return 0 }

// BusinessRejectRefID implements MessageRejectError.
func (RejectLogon) BusinessRejectRefID() string { return "" }

// IsBusinessReject implements MessageRejectError.
func (RejectLogon) IsBusinessReject() bool { return false }

type messageRejectError struct {
	rejectReason        int
	text                string
	businessRejectRefID string
	refTagID            *Tag
	isBusinessReject    bool
}

func (e messageRejectError) Error() string               { return e.text }
func (e messageRejectError) RefTagID() *Tag              { return e.refTagID }
func (e messageRejectError) RejectReason() int           { return e.rejectReason }
func (e messageRejectError) BusinessRejectRefID() string { return e.businessRejectRefID }
func (e messageRejectError) IsBusinessReject() bool      { return e.isBusinessReject }

// NewMessageRejectError returns a MessageRejectError with the given optional error message, reject reason, and optional reftagid.
func NewMessageRejectError(err string, rejectReason int, refTagID *Tag) MessageRejectError {
	return messageRejectError{text: err, rejectReason: rejectReason, refTagID: refTagID}
}

// NewBusinessMessageRejectError returns a MessageRejectError with the given optional error mesage, reject reason, and optional reftagid.
// Reject is treated as a business level reject.
func NewBusinessMessageRejectError(err string, rejectReason int, refTagID *Tag) MessageRejectError {
	return messageRejectError{text: err, rejectReason: rejectReason, refTagID: refTagID, isBusinessReject: true}
}

// NewBusinessMessageRejectErrorWithRefID returns a MessageRejectError with the given optional error mesage, reject reason, refID, and optional reftagid.
// Reject is treated as a business level reject.
func NewBusinessMessageRejectErrorWithRefID(err string, rejectReason int, businessRejectRefID string, refTagID *Tag) MessageRejectError {
	return messageRejectError{text: err, rejectReason: rejectReason, refTagID: refTagID, businessRejectRefID: businessRejectRefID, isBusinessReject: true}
}

// IncorrectDataFormatForValue returns an error indicating a field that cannot be parsed as the type required.
func IncorrectDataFormatForValue(tag Tag) MessageRejectError {
	return NewMessageRejectError("Incorrect data format for value", RejectReasonIncorrectDataFormatForValue, &tag)
}

// repeatingGroupFieldsOutOfOrder returns an error indicating a problem parsing repeating groups fields.
func repeatingGroupFieldsOutOfOrder(tag Tag, reason string) MessageRejectError {
	if reason != "" {
		reason = fmt.Sprintf("Repeating group fields out of order (%s)", reason)
	} else {
		reason = "Repeating group fields out of order"
	}
	return NewMessageRejectError(reason, RejectReasonRepeatingGroupFieldsOutOfOrder, &tag)
}

// ValueIsIncorrect returns an error indicating a field with value that is not valid.
func ValueIsIncorrect(tag Tag) MessageRejectError {
	return NewMessageRejectError("Value is incorrect (out of range) for this tag", RejectReasonValueIsIncorrect, &tag)
}

// ConditionallyRequiredFieldMissing indicates that the requested field could not be found in the FIX message.
func ConditionallyRequiredFieldMissing(tag Tag) MessageRejectError {
	return NewBusinessMessageRejectError(fmt.Sprintf("Conditionally Required Field Missing (%d)", tag), RejectReasonConditionallyRequiredFieldMissing, &tag)
}

// valueIsIncorrectNoTag returns an error indicating a field with value that is not valid.
// FIXME: to be compliant with legacy tests, for certain value issues, do not include reftag? (11c_NewSeqNoLess).
func valueIsIncorrectNoTag() MessageRejectError {
	return NewMessageRejectError("Value is incorrect (out of range) for this tag", RejectReasonValueIsIncorrect, nil)
}

// InvalidMessageType returns an error to indicate an invalid message type.
func InvalidMessageType() MessageRejectError {
	return NewMessageRejectError("Invalid MsgType", RejectReasonInvalidMsgType, nil)
}

// UnsupportedMessageType returns an error to indicate an unhandled message.
func UnsupportedMessageType() MessageRejectError {
	return NewBusinessMessageRejectError("Unsupported Message Type", RejectReasonUnsupportedMessageType, nil)
}

// TagNotDefinedForThisMessageType returns an error for an invalid tag appearing in a message.
func TagNotDefinedForThisMessageType(tag Tag) MessageRejectError {
	return NewMessageRejectError("Tag not defined for this message type", RejectReasonTagNotDefinedForThisMessageType, &tag)
}

// tagAppearsMoreThanOnce return an error for multiple tags in a message not detected as a repeating group.
func tagAppearsMoreThanOnce(tag Tag) MessageRejectError {
	return NewMessageRejectError("Tag appears more than once", RejectReasonTagAppearsMoreThanOnce, &tag)
}

// RequiredTagMissing returns a validation error when a required field cannot be found in a message.
func RequiredTagMissing(tag Tag) MessageRejectError {
	return NewMessageRejectError("Required tag missing", RejectReasonRequiredTagMissing, &tag)
}

// incorrectNumInGroupCountForRepeatingGroup returns a validation error when the num in group value for a group does not match actual group size.
func incorrectNumInGroupCountForRepeatingGroup(tag Tag) MessageRejectError {
	return NewMessageRejectError("Incorrect NumInGroup count for repeating group", RejectReasonIncorrectNumInGroupCountForRepeatingGroup, &tag)
}

// tagSpecifiedOutOfRequiredOrder returns validation error when the group order does not match the spec.
func tagSpecifiedOutOfRequiredOrder(tag Tag) MessageRejectError {
	return NewMessageRejectError("Tag specified out of required order", RejectReasonTagSpecifiedOutOfRequiredOrder, &tag)
}

// TagSpecifiedWithoutAValue returns a validation error for when a field has no value.
func TagSpecifiedWithoutAValue(tag Tag) MessageRejectError {
	return NewMessageRejectError("Tag specified without a value", RejectReasonTagSpecifiedWithoutAValue, &tag)
}

// InvalidTagNumber returns a validation error for messages with invalid tags.
func InvalidTagNumber(tag Tag) MessageRejectError {
	return NewMessageRejectError("Invalid tag number", RejectReasonInvalidTagNumber, &tag)
}

// compIDProblem creates a reject for msg where msg has invalid comp id values.
func compIDProblem() MessageRejectError {
	return NewMessageRejectError("CompID problem", RejectReasonCompIDProblem, nil)
}

// sendingTimeAccuracyProblem creates a reject for a msg with stale or invalid sending time.
func sendingTimeAccuracyProblem() MessageRejectError {
	return NewMessageRejectError("SendingTime accuracy problem", RejectReasonSendingTimeAccuracyProblem, nil)
}
