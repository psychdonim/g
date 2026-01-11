package tcp

import (
	"bufio"
	"errors"
	"log"
	"net"

	"gitlab.com/psychdonim/G/pkg/interfaces"
)

type TcpServer struct {
	listener    *net.TCPListener
	queryEngine interfaces.QueryEngine
}

func (s *TcpServer) Start() error {
	s.listen()
	return s.loop()
}

func (s *TcpServer) listen() {
	s.listener = must(net.ListenTCP("tcp", &net.TCPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 80085,
	}))
}

func (s *TcpServer) loop() error {
	for {
		c, err := s.listener.AcceptTCP()
		if err != nil {
			if inner := s.Stop(); inner != nil {
				err = errors.Join(err, inner)
			}
			return err
		}

		go s.handleConnection(c)
	}
}

func (s *TcpServer) handleConnection(conn *net.TCPConn) {
	scanner := bufio.NewScanner(conn)
	query := scanner.Text()
	s.queryEngine.Execute(query)
	result := s.queryEngine.LastResult()
	conn.Write([]byte(result))
}

func (s *TcpServer) Hook(q interfaces.QueryEngine) error {
	s.queryEngine = q
	return nil
}

func (s *TcpServer) Stop() error {
	if s.listener == nil {
		return errors.New("server is already stopped")
	}

	err := s.listener.Close()
	s.listener = nil
	return err
}

func must[TReturn any](returnValue TReturn, err error) TReturn {
	if err != nil {
		log.Fatal(err)
	}

	return returnValue
}
