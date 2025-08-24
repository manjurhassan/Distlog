package logit

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

func NewHttpServer(addr string) *http.Server {
	httpServer := newHttpServer()
	router := mux.NewRouter()
	router.HandleFunc("/", httpServer.handleProduce).Methods("POST")
	router.HandleFunc("/", httpServer.handleConsume).Methods("GET")
	return &http.Server{
		Addr:    addr,
		Handler: router,
	}
}

type httpServer struct {
	Log *Log
}

func newHttpServer() *httpServer {
	return &httpServer{
		Log: NewLog(),
	}
}

type ProduceRequest struct {
	Record Record `json:"record"`
}

type ProduceResponse struct {
	Offset uint64 `json:"offset"`
}

type ConsumeRequest struct {
	Offset uint64 `json:"offset"`
}

type ConsumeResponse struct {
	Record Record `json:"record"`
}

func (s *httpServer) handleProduce(w http.ResponseWriter, r *http.Request) {
	var request ProduceRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	s.handleError(w, err, http.StatusBadRequest)

	offset, err := s.Log.Append(request.Record)
	s.handleError(w, err, http.StatusInternalServerError)

	response := ProduceResponse{Offset: offset}

	err = json.NewEncoder(w).Encode(response)
	s.handleError(w, err, http.StatusInternalServerError)
}

func (s *httpServer) handleConsume(w http.ResponseWriter, r *http.Request) {
	var request ConsumeRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		s.handleError(w, err, http.StatusBadRequest)
		return
	}

	record, err := s.Log.Read(request.Offset)

	if err == ErrOffsetNotFound {
		s.handleError(w, err, http.StatusNotFound)
		return
	}

	if err != nil {
		s.handleError(w, err, http.StatusInternalServerError)
		return
	}

	response := ConsumeResponse{Record: record}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		s.handleError(w, err, http.StatusInternalServerError)
	}
}

func (s *httpServer) handleError(
	w http.ResponseWriter, err error, errorCode int,
) {
	if err != nil {
		http.Error(w, err.Error(), errorCode)
	}
}
