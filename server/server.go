package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"strings"
	"sync"
)

type User struct {
	ID         int
	Name       string
	Email      string
	PosX       int
	PosY       int
	LastSeqNum int
}

type UserService struct {
	mu     sync.Mutex
	users  map[int]User
	nextID int
}

type CreateUserRequest struct {
	Name  string
	Email string
}

type UpdateUserPositionRequest struct {
	ID     int
	PosX   int
	PosY   int
	SeqNum int
}

func (s *UserService) CreateUser(req *CreateUserRequest, resp *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++

	userName := req.Name
	if userName == "" {
		userName = fmt.Sprintf("Jogador %d", s.nextID)
	}

	log.Printf("RPC: CreateUser (Name: %s)", userName)

	user := User{ID: s.nextID, Name: userName, Email: req.Email, PosX: 0, PosY: 0}
	s.users[user.ID] = user
	*resp = user
	return nil
}

func (s *UserService) ListUsers(_ *struct{}, resp *[]User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	userList := make([]User, 0, len(s.users))
	for _, user := range s.users {
		userList = append(userList, user)
	}
	*resp = userList

	var userNames []string
	for _, user := range userList {
		userNames = append(userNames, user.Name)
	}
	log.Printf("RPC: ListUsers. Enviando %d usuários: %s", len(userList), strings.Join(userNames, ", "))

	return nil
}

func (s *UserService) UpdateUserPosition(req *UpdateUserPositionRequest, resp *struct{}) error {
	log.Printf("RPC: UpdateUserPosition (ID: %d, PosX: %d, PosY: %d, SeqNum: %d)", req.ID, req.PosX, req.PosY, req.SeqNum)
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[req.ID]
	if !ok {
		return errors.New("usuário não encontrado")
	}

	if req.SeqNum > user.LastSeqNum {
		user.PosX = req.PosX
		user.PosY = req.PosY
		user.LastSeqNum = req.SeqNum
		s.users[req.ID] = user
	} else {
		log.Printf("Comando duplicado ou antigo recebido para o usuário %d. SeqNum recebido: %d, Último SeqNum: %d. Ignorando.", req.ID, req.SeqNum, user.LastSeqNum)
	}

	return nil
}

func main() {
	service := &UserService{
		users:  make(map[int]User),
		nextID: 0,
	}

	rpc.Register(service)
	listener, err := net.Listen("tcp", ":8932")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Servidor RPC iniciado em :8932")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Erro ao aceitar conexão:", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
