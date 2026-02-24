package instrumentation

import (
	errors "git.worten.net/fcd/packages/error"
)

//TODO: review

var DEAD_LETTER_LIST = []errors.ServiceError{}

const (
	PANIC errors.ServiceError = `PANIC`

	ERROR_INIT errors.ServiceError = `ERROR INIT`

	ERROR_CONSUMER errors.ServiceError = `ERROR CONSUMER`

	ERROR_DOCDB_INIT errors.ServiceError = `ERROR DOCDB INIT`

	ERROR_ES_QUERY_BUILDER errors.ServiceError = `ERROR ES QUERY BUILDER`

	ERROR_API_HANDLER errors.ServiceError = `ERROR API HANDLER`

	ERROR_API_FILTER errors.ServiceError = `ERROR API FILTER`

	ERROR_EXTRACTOR errors.ServiceError = `ERROR EXTRACTOR`

	ERROR_ADAPTER errors.ServiceError = `ERROR ADAPTER`

	ERROR_INFO errors.ServiceError = `ERROR INFO`

	ERROR_INDEXER_UPLOAD errors.ServiceError = `ERROR INDEXER UPLOAD`
)

func CheckDLError(err error) bool {

	var iError = err

	for iError != nil {
		for _, dlErr := range DEAD_LETTER_LIST {
			if dlErr == errors.GetService(iError).GetType() {
				return true
			}
		}

		iError = errors.Unwrap(iError)
	}

	return false
}
