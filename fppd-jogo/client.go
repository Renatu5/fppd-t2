package main

import (
	"fmt"
	"log"
	"net/rpc"
	"time"
)

var (
	rpcClient   *rpc.Client
	localUser   User
	localSeqNum int
)

type UpdateUserPositionRequest struct {
	ID     int
	PosX   int
	PosY   int
	SeqNum int
}

type User struct {
	ID   int
	Name string
	PosX int
	PosY int
}
type CreateUserRequest struct {
	Name  string
	Email string
}

func connectToServer(address string, username string) {
	var err error
	rpcClient, err = rpc.Dial("tcp", address)
	if err != nil {
		log.Fatal("Erro ao conectar:", err)
	}

	createReq := CreateUserRequest{Name: username}
	err = rpcClient.Call("UserService.CreateUser", &createReq, &localUser)
	if err != nil {
		log.Fatal("Erro ao criar usuário:", err)
	}
	fmt.Println("Usuário criado:", localUser)

	var allUsers []User
	args := struct{}{}
	err = rpcClient.Call("UserService.ListUsers", &args, &allUsers)
	if err != nil {
		log.Fatal("Erro ao listar usuários:", err)
	}

	fmt.Println("Todos os usuários:")
	for _, u := range allUsers {
		fmt.Printf("ID: %d, Nome: %s, PosX: %d, PosY: %d\n", u.ID, u.Name, u.PosX, u.PosY)
	}
}

func sendPositionUpdateWithRetry(posX, posY int) {
	if rpcClient == nil {
		log.Println("RPC client não conectado.")
		return
	}

	localSeqNum++
	req := UpdateUserPositionRequest{
		ID:     localUser.ID,
		PosX:   posX,
		PosY:   posY,
		SeqNum: localSeqNum,
	}

	const maxRetries = 3
	for i := 0; i < maxRetries; i++ {
		var resp struct{}
		err := rpcClient.Call("UserService.UpdateUserPosition", &req, &resp)
		if err == nil {
			return
		}

		log.Printf("Erro ao atualizar posição (tentativa %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(1 * time.Second)
	}

	log.Printf("Falha ao atualizar posição após %d tentativas.", maxRetries)
}

func getOtherPlayers() []User {
	if rpcClient == nil {
		return nil
	}
	var allUsers []User
	args := struct{}{}
	err := rpcClient.Call("UserService.ListUsers", &args, &allUsers)
	if err != nil {
		log.Println("Erro ao listar usuários:", err)
		return nil
	}
	return allUsers
}
