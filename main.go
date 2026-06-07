package main

import (
	"log/slog"
	"net"
)

const defaultListner=":5001"

type Config struct{
	ListenAddr string
}

type Server struct{

	Config 
	peers map[*Peer]bool
	ln net.Listener
	addPeerch chan *Peer
}

func NewServer(cfg Config)*Server{
	if len(cfg.ListenAddr)==0{
		cfg.ListenAddr=defaultListner
	}
	return &Server{
		Config: cfg,
		peers: make(map[*Peer]bool),
		addPeerch:make(chan *Peer) ,
	}
}



func (s *Server) Start() error{
	ln,err:=net.Listen("tcp",s.ListenAddr)

	if err!=nil{
		return err
	}

	s.ln=ln

	return s.acceptLoop()

}


func (s *Server)loop(){
	
}


func (s *Server) acceptLoop() error{
for{
	conn,err:=s.ln.Accept();

	if err!=nil{
		slog.Error("accept error", "err",err)
		continue
	}
	go s.handleConn(conn)

}
}


func (s *Server)handleConn(conn net.Conn){


}

func main(){

}