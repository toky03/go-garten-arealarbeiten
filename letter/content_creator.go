package letter

import (
	"strings"
)

func replacePlaceholdersParagraph(inputParagraph, dateRundgang, dueDate string) string {
	replacedLastRundgang := strings.ReplaceAll(inputParagraph, "{dateRundgang}", dateRundgang)
	return strings.ReplaceAll(replacedLastRundgang, "{dueDate}", dueDate)
}

func replacePlaceholdersSecondParagraph(inputParagraph, lastRemindDate, lastReason string) string {
	replacedLastRundgang := strings.ReplaceAll(inputParagraph, "{lastRemindDate}", lastRemindDate)
	return strings.ReplaceAll(replacedLastRundgang, "{lastReason}", lastReason)
}
