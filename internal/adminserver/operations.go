package adminserver

import (
	"errors"
	"io/fs"
	"net/http"
	"time"
)

// LinkStats describes manager writes since this manager started.
type LinkStats struct {
	Bytes       uint64     `json:"bytes_sent"`
	ConnectedAt *time.Time `json:"last_connected_at,omitempty"`
	SentAt      *time.Time `json:"last_sent_at,omitempty"`
}

type Operations struct {
	Stats   func([16]byte) LinkStats
	Remove  func([16]byte) error
	OpenKit openKitFunc
}

func (o Operations) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := deviceID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := o.Remove(id); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to revoke display", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
