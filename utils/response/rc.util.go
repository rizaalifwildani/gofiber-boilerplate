package responseutils

type ResponseCode struct {
	HttpCode int    `json:"httpCode"`
	Suffix   string `json:"suffix"`
	Message  string `json:"message"`
}

var HC_200 = struct {
	SUCCESSFUL       ResponseCode
	RECORD_NOT_FOUND ResponseCode
}{
	SUCCESSFUL:       ResponseCode{200, "00", "successfull"},
	RECORD_NOT_FOUND: ResponseCode{200, "01", "record not found"},
}

var HC_401 = struct {
	UNAUTHORIZED ResponseCode
}{
	UNAUTHORIZED: ResponseCode{401, "01", "unauthorized"},
}

var HC_422 = struct {
	INVALID_REQUEST_DATA ResponseCode
	INVALID_HEADER       ResponseCode
	INVALID_PARAM_USAGE  ResponseCode
}{
	INVALID_REQUEST_DATA: ResponseCode{422, "01", "invalid request data"},
	INVALID_HEADER:       ResponseCode{422, "02", "invalid request header"},
	INVALID_PARAM_USAGE:  ResponseCode{422, "03", "invalid param usage"},
}

var HC_409 = struct {
	DATA_CONFLICT ResponseCode
}{
	DATA_CONFLICT: ResponseCode{409, "01", "data conflict"},
}

var HC_500 = struct {
	GENERAL_ERROR      ResponseCode
	FAILED_CREATE_DATA ResponseCode
	FAILED_UPDATE_DATA ResponseCode
	FAILED_FIND_DATA   ResponseCode
}{
	GENERAL_ERROR:      ResponseCode{500, "01", "general error"},
	FAILED_CREATE_DATA: ResponseCode{500, "02", "failed to create data"},
	FAILED_UPDATE_DATA: ResponseCode{500, "03", "failed to update data"},
	FAILED_FIND_DATA:   ResponseCode{500, "04", "failed to find data"},
}
