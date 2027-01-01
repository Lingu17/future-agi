package common

import "strings"

// DataURI is the media type, without its parameters, and the base64 data of a data
// address: data:application/pdf;filename=a.pdf;base64,JVBERi0. The data is "" when the
// address says that it is not base64. https://www.rfc-editor.org/rfc/rfc2397
func DataURI(uri string) (mediaType, data string) {
	if len(uri) < 5 || !strings.EqualFold(uri[:5], "data:") {
		return "", ""
	}
	head, data, _ := strings.Cut(uri[5:], ",")
	mediaType, parameters, ok := strings.Cut(head, ";")
	if !ok {
		return "", ""
	}
	if last := parameters[strings.LastIndexByte(parameters, ';')+1:]; !strings.EqualFold(last, "base64") {
		return mediaType, ""
	}
	return mediaType, data
}
