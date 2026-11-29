package tvchannels

// TvSignal represents a transmission signal of a TV channel,
// with its URL, priority and browser, refresh and buffer options.
type TvSignal struct {
	URL                string
	Priority           int
	NeedBrowser        bool
	NeedRefresh        bool
	RefreshRateSeconds int
	BufferEnabled      bool
	BufferSize         int
}

// Empty reports whether the signal is empty.
// It returns true when all signal fields hold their zero value.
func (sig *TvSignal) Empty() bool {
	return *sig == TvSignal{}
}

// Validate checks that the signal fields are valid.
// An empty signal is considered valid and returns nil.
// It returns nil if the signal is valid; otherwise it returns a
// validation error (ErrInvalidSignalURL, ErrInvalidSignalPriority,
// ErrInvalidRefreshRateSeconds or ErrInvalidBufferSize).
func (sig *TvSignal) Validate() error {
	if sig.Empty() {
		return nil
	}

	if sig.URL == "" {
		return ErrInvalidSignalURL
	}

	if sig.Priority < 1 {
		return ErrInvalidSignalPriority
	}

	if sig.NeedRefresh && sig.RefreshRateSeconds < 5 {
		return ErrInvalidRefreshRateSeconds
	}

	if sig.BufferEnabled && sig.BufferSize <= 0 {
		return ErrInvalidBufferSize
	}

	return nil
}

// TvSignalSet is a fixed set of up to 5 TV signals.
type TvSignalSet [5]TvSignal

// Empty reports whether all signals in the set are empty.
// It returns true when the set contains no signal with data.
func (set TvSignalSet) Empty() bool {
	isEmpty := true
	for _, tvsignal := range set {
		isEmpty = isEmpty && tvsignal.Empty()
	}

	return isEmpty
}

// Validate checks each non-empty signal in the set.
// It returns nil if all signals are valid; otherwise it returns
// the first validation error found.
func (set TvSignalSet) Validate() error {
	for _, signal := range set {
		if signal.Empty() {
			continue
		}

		if err := signal.Validate(); err != nil {
			return err
		}
	}

	return nil
}
