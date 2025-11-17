package gn

type ServerError struct {
	Err  error
	Conn *Connection
	Serv *Server
}
