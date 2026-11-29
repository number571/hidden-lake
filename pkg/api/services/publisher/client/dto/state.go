package dto

func MessageStateIsValid(pValue uint64) bool {
	return pValue != uint64(cBeginFlagState) && pValue < uint64(cEndFlagState)
}
